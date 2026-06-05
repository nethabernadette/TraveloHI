package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/travelohi/services/wallet/internal/cache"
	"github.com/travelohi/services/wallet/internal/domain"
	"github.com/travelohi/services/wallet/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrCurrencyMismatch  = errors.New("currency mismatch")
	ErrCouponInvalid     = errors.New("coupon invalid or fully redeemed")
	ErrCouponUsed        = errors.New("coupon already redeemed by this user")
)

const (
	balanceCacheTTL = 60 * time.Second
)

type WalletService interface {
	GetBalance(ctx context.Context, userID, currency string) (int64, error)
	GetLedger(ctx context.Context, userID string, page, pageSize int) ([]domain.LedgerEntry, int64, error)
	GrantInitialBalance(ctx context.Context, userID string, amount int64, currency string) (*domain.LedgerEntry, error)
	RedeemCoupon(ctx context.Context, userID, code string) (*domain.LedgerEntry, error)
	Debit(ctx context.Context, in MoveInput) (*domain.LedgerEntry, error)
	Credit(ctx context.Context, in MoveInput) (*domain.LedgerEntry, error)
}

type MoveInput struct {
	UserID         string
	Amount         int64
	Currency       string
	RefType        string
	RefID          string
	IdempotencyKey string
	Reason         string
}

type walletService struct {
	ledger  repository.LedgerRepository
	coupons repository.CouponRepository
	cache   *cache.Cache
	logger  *slog.Logger

	defaultCurrency string
	initialAmount   int64
}

type Deps struct {
	Ledger          repository.LedgerRepository
	Coupons         repository.CouponRepository
	Cache           *cache.Cache
	Logger          *slog.Logger
	DefaultCurrency string
	InitialAmount   int64
}

func NewWalletService(d Deps) WalletService {
	if d.DefaultCurrency == "" {
		d.DefaultCurrency = "USD"
	}
	if d.InitialAmount <= 0 {
		d.InitialAmount = 100_000 // 1,000.00 in minor units
	}
	return &walletService{
		ledger:          d.Ledger,
		coupons:         d.Coupons,
		cache:           d.Cache,
		logger:          d.Logger,
		defaultCurrency: d.DefaultCurrency,
		initialAmount:   d.InitialAmount,
	}
}

func (s *walletService) GetBalance(ctx context.Context, userID, currency string) (int64, error) {
	if currency == "" {
		currency = s.defaultCurrency
	}
	key := s.balanceKey(userID, currency)
	if v, ok, _ := s.cache.GetInt(key); ok {
		return v, nil
	}
	bal, err := s.ledger.BalanceFor(ctx, userID, currency)
	if err != nil {
		return 0, status.Error(codes.Internal, err.Error())
	}
	_ = s.cache.SetInt(key, bal, balanceCacheTTL)
	return bal, nil
}

func (s *walletService) GetLedger(ctx context.Context, userID string, page, pageSize int) ([]domain.LedgerEntry, int64, error) {
	entries, total, err := s.ledger.ListForUser(ctx, userID, page, pageSize)
	if err != nil {
		return nil, 0, status.Error(codes.Internal, err.Error())
	}
	return entries, total, nil
}

func (s *walletService) GrantInitialBalance(ctx context.Context, userID string, amount int64, currency string) (*domain.LedgerEntry, error) {
	if userID == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	if currency == "" {
		currency = s.defaultCurrency
	}
	if amount <= 0 {
		amount = s.initialAmount
	}
	return s.insertWithIdempotency(ctx, &domain.LedgerEntry{
		UserID:         userID,
		Kind:           "CREDIT",
		Amount:         amount,
		Currency:       currency,
		RefType:        "INITIAL_GRANT",
		RefID:          userID,
		IdempotencyKey: "initial:" + userID,
		Reason:         "Welcome credit",
	})
}

func (s *walletService) RedeemCoupon(ctx context.Context, userID, code string) (*domain.LedgerEntry, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if userID == "" || code == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id and code are required")
	}
	c, err := s.coupons.RedeemAtomically(ctx, code, userID)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrDuplicate):
			return nil, status.Error(codes.AlreadyExists, ErrCouponUsed.Error())
		case errors.Is(err, repository.ErrNotFound):
			return nil, status.Error(codes.NotFound, ErrCouponInvalid.Error())
		default:
			return nil, status.Error(codes.Internal, err.Error())
		}
	}
	return s.insertWithIdempotency(ctx, &domain.LedgerEntry{
		UserID:         userID,
		Kind:           "CREDIT",
		Amount:         c.Amount,
		Currency:       c.Currency,
		RefType:        "COUPON",
		RefID:          code,
		IdempotencyKey: fmt.Sprintf("coupon:%s:%s", code, userID),
		Reason:         "Coupon redeemed",
	})
}

func (s *walletService) Debit(ctx context.Context, in MoveInput) (*domain.LedgerEntry, error) {
	if err := validateMove(in); err != nil {
		return nil, err
	}
	if in.Currency == "" {
		in.Currency = s.defaultCurrency
	}
	bal, err := s.ledger.BalanceFor(ctx, in.UserID, in.Currency)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if bal < in.Amount {
		return nil, status.Error(codes.FailedPrecondition, ErrInsufficientFunds.Error())
	}
	return s.insertWithIdempotency(ctx, &domain.LedgerEntry{
		UserID:         in.UserID,
		Kind:           "DEBIT",
		Amount:         in.Amount,
		Currency:       in.Currency,
		RefType:        defaultRef(in.RefType),
		RefID:          in.RefID,
		IdempotencyKey: in.IdempotencyKey,
		Reason:         in.Reason,
	})
}

func (s *walletService) Credit(ctx context.Context, in MoveInput) (*domain.LedgerEntry, error) {
	if err := validateMove(in); err != nil {
		return nil, err
	}
	if in.Currency == "" {
		in.Currency = s.defaultCurrency
	}
	return s.insertWithIdempotency(ctx, &domain.LedgerEntry{
		UserID:         in.UserID,
		Kind:           "CREDIT",
		Amount:         in.Amount,
		Currency:       in.Currency,
		RefType:        defaultRef(in.RefType),
		RefID:          in.RefID,
		IdempotencyKey: in.IdempotencyKey,
		Reason:         in.Reason,
	})
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// insertWithIdempotency creates a ledger entry; if the idempotency key already
// exists, returns the existing entry instead of erroring. Invalidates the
// cached balance on every successful insert.
func (s *walletService) insertWithIdempotency(ctx context.Context, e *domain.LedgerEntry) (*domain.LedgerEntry, error) {
	err := s.ledger.Create(ctx, e)
	switch {
	case err == nil:
		s.invalidateBalance(e.UserID, e.Currency)
		return e, nil
	case errors.Is(err, repository.ErrDuplicate):
		existing, fErr := s.ledger.FindByIdempotencyKey(ctx, e.IdempotencyKey)
		if fErr != nil {
			return nil, status.Error(codes.Internal, fErr.Error())
		}
		return existing, nil
	default:
		return nil, status.Error(codes.Internal, err.Error())
	}
}

func (s *walletService) invalidateBalance(userID, currency string) {
	if err := s.cache.Delete(s.balanceKey(userID, currency)); err != nil {
		s.logger.Warn("balance cache delete failed", "err", err)
	}
}

func (s *walletService) balanceKey(userID, currency string) string {
	return "wallet:balance:" + currency + ":" + userID
}

func validateMove(in MoveInput) error {
	if in.UserID == "" {
		return status.Error(codes.InvalidArgument, "user_id is required")
	}
	if in.Amount <= 0 {
		return status.Error(codes.InvalidArgument, "amount must be positive")
	}
	if in.IdempotencyKey == "" {
		return status.Error(codes.InvalidArgument, "idempotency_key is required")
	}
	return nil
}

func defaultRef(t string) string {
	if t == "" {
		return "ADJUSTMENT"
	}
	return t
}
