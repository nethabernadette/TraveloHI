package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/travelohi/backend/services/wallet/internal/cache"
	"github.com/travelohi/backend/services/wallet/internal/domain"
	"github.com/travelohi/backend/services/wallet/internal/repository"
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
	Debit(ctx context.Context, input MoveInput) (*domain.LedgerEntry, error)
	Credit(ctx context.Context, input MoveInput) (*domain.LedgerEntry, error)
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

type Dependencies struct {
	Ledger          repository.LedgerRepository
	Coupons         repository.CouponRepository
	Cache           *cache.Cache
	Logger          *slog.Logger
	DefaultCurrency string
	InitialAmount   int64
}

func NewWalletService(deps Dependencies) WalletService {
	if deps.DefaultCurrency == "" {
		deps.DefaultCurrency = "USD"
	}
	if deps.InitialAmount <= 0 {
		deps.InitialAmount = 100_000
	}
	return &walletService{
		ledger:          deps.Ledger,
		coupons:         deps.Coupons,
		cache:           deps.Cache,
		logger:          deps.Logger,
		defaultCurrency: deps.DefaultCurrency,
		initialAmount:   deps.InitialAmount,
	}
}

func (service *walletService) GetBalance(ctx context.Context, userID, currency string) (int64, error) {
	if currency == "" {
		currency = service.defaultCurrency
	}
	key := service.balanceKey(userID, currency)
	if v, ok, _ := service.cache.GetInt(key); ok {
		return v, nil
	}
	bal, err := service.ledger.BalanceFor(ctx, userID, currency)
	if err != nil {
		return 0, status.Error(codes.Internal, err.Error())
	}
	_ = service.cache.SetInt(key, bal, balanceCacheTTL)
	return bal, nil
}

func (service *walletService) GetLedger(ctx context.Context, userID string, page, pageSize int) ([]domain.LedgerEntry, int64, error) {
	entries, total, err := service.ledger.ListForUser(ctx, userID, page, pageSize)
	if err != nil {
		return nil, 0, status.Error(codes.Internal, err.Error())
	}
	return entries, total, nil
}

func (service *walletService) GrantInitialBalance(ctx context.Context, userID string, amount int64, currency string) (*domain.LedgerEntry, error) {
	if userID == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	if currency == "" {
		currency = service.defaultCurrency
	}
	if amount <= 0 {
		amount = service.initialAmount
	}
	return service.insertWithIdempotency(ctx, &domain.LedgerEntry{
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

func (service *walletService) RedeemCoupon(ctx context.Context, userID, code string) (*domain.LedgerEntry, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if userID == "" || code == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id and code are required")
	}
	coupon, err := service.coupons.RedeemAtomically(ctx, code, userID)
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
	return service.insertWithIdempotency(ctx, &domain.LedgerEntry{
		UserID:         userID,
		Kind:           "CREDIT",
		Amount:         coupon.Amount,
		Currency:       coupon.Currency,
		RefType:        "COUPON",
		RefID:          code,
		IdempotencyKey: fmt.Sprintf("coupon:%s:%s", code, userID),
		Reason:         "Coupon redeemed",
	})
}

func (service *walletService) Debit(ctx context.Context, input MoveInput) (*domain.LedgerEntry, error) {
	if err := validateMove(input); err != nil {
		return nil, err
	}
	if input.Currency == "" {
		input.Currency = service.defaultCurrency
	}
	bal, err := service.ledger.BalanceFor(ctx, input.UserID, input.Currency)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if bal < input.Amount {
		return nil, status.Error(codes.FailedPrecondition, ErrInsufficientFunds.Error())
	}
	return service.insertWithIdempotency(ctx, &domain.LedgerEntry{
		UserID:         input.UserID,
		Kind:           "DEBIT",
		Amount:         input.Amount,
		Currency:       input.Currency,
		RefType:        defaultRef(input.RefType),
		RefID:          input.RefID,
		IdempotencyKey: input.IdempotencyKey,
		Reason:         input.Reason,
	})
}

func (service *walletService) Credit(ctx context.Context, input MoveInput) (*domain.LedgerEntry, error) {
	if err := validateMove(input); err != nil {
		return nil, err
	}
	if input.Currency == "" {
		input.Currency = service.defaultCurrency
	}
	return service.insertWithIdempotency(ctx, &domain.LedgerEntry{
		UserID:         input.UserID,
		Kind:           "CREDIT",
		Amount:         input.Amount,
		Currency:       input.Currency,
		RefType:        defaultRef(input.RefType),
		RefID:          input.RefID,
		IdempotencyKey: input.IdempotencyKey,
		Reason:         input.Reason,
	})
}

func (service *walletService) insertWithIdempotency(ctx context.Context, entry *domain.LedgerEntry) (*domain.LedgerEntry, error) {
	err := service.ledger.Create(ctx, entry)
	switch {
	case err == nil:
		service.invalidateBalance(entry.UserID, entry.Currency)
		return entry, nil
	case errors.Is(err, repository.ErrDuplicate):
		existing, fErr := service.ledger.FindByIdempotencyKey(ctx, entry.IdempotencyKey)
		if fErr != nil {
			return nil, status.Error(codes.Internal, fErr.Error())
		}
		return existing, nil
	default:
		return nil, status.Error(codes.Internal, err.Error())
	}
}

func (service *walletService) invalidateBalance(userID, currency string) {
	if err := service.cache.Delete(service.balanceKey(userID, currency)); err != nil {
		service.logger.Warn("balance cache delete failed", "err", err)
	}
}

func (service *walletService) balanceKey(userID, currency string) string {
	return "wallet:balance:" + currency + ":" + userID
}

func validateMove(input MoveInput) error {
	if input.UserID == "" {
		return status.Error(codes.InvalidArgument, "user_id is required")
	}
	if input.Amount <= 0 {
		return status.Error(codes.InvalidArgument, "amount must be positive")
	}
	if input.IdempotencyKey == "" {
		return status.Error(codes.InvalidArgument, "idempotency_key is required")
	}
	return nil
}

func defaultRef(text string) string {
	if text == "" {
		return "ADJUSTMENT"
	}
	return text
}
