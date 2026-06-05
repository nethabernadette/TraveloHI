package repository

import (
	"context"
	"errors"

	"github.com/travelohi/services/wallet/internal/domain"
	"gorm.io/gorm"
)

var (
	ErrNotFound  = errors.New("not found")
	ErrDuplicate = errors.New("duplicate idempotency_key")
)

type LedgerRepository interface {
	Create(ctx context.Context, e *domain.LedgerEntry) error
	FindByIdempotencyKey(ctx context.Context, key string) (*domain.LedgerEntry, error)
	BalanceFor(ctx context.Context, userID, currency string) (int64, error)
	ListForUser(ctx context.Context, userID string, page, pageSize int) ([]domain.LedgerEntry, int64, error)
}

type ledgerRepository struct{ db *gorm.DB }

func NewLedgerRepository(db *gorm.DB) LedgerRepository { return &ledgerRepository{db: db} }

func (r *ledgerRepository) Create(ctx context.Context, e *domain.LedgerEntry) error {
	if err := r.db.WithContext(ctx).Create(e).Error; err != nil {
		// gorm-postgres surfaces unique violations as the wrapped pgconn error;
		// matching on substring keeps us free of a direct pgconn dependency.
		if errors.Is(err, gorm.ErrDuplicatedKey) || containsAny(err.Error(), "duplicate key", "unique constraint") {
			return ErrDuplicate
		}
		return err
	}
	return nil
}

func (r *ledgerRepository) FindByIdempotencyKey(ctx context.Context, key string) (*domain.LedgerEntry, error) {
	var e domain.LedgerEntry
	if err := r.db.WithContext(ctx).Where("idempotency_key = ?", key).First(&e).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &e, nil
}

// BalanceFor sums credits - debits for a user/currency. Returns 0 with no
// error when the user has no entries yet.
func (r *ledgerRepository) BalanceFor(ctx context.Context, userID, currency string) (int64, error) {
	type row struct{ Amount int64 }
	var out row
	q := r.db.WithContext(ctx).
		Table("ledger_entries").
		Select("COALESCE(SUM(CASE WHEN kind = 'CREDIT' THEN amount ELSE -amount END), 0) AS amount").
		Where("user_id = ? AND currency = ?", userID, currency)
	if err := q.Scan(&out).Error; err != nil {
		return 0, err
	}
	return out.Amount, nil
}

func (r *ledgerRepository) ListForUser(ctx context.Context, userID string, page, pageSize int) ([]domain.LedgerEntry, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}
	var total int64
	if err := r.db.WithContext(ctx).Model(&domain.LedgerEntry{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var out []domain.LedgerEntry
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&out).Error
	return out, total, err
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if len(sub) > 0 && indexOf(s, sub) >= 0 {
			return true
		}
	}
	return false
}

func indexOf(s, sub string) int {
	// small inline strings.Index to avoid an extra import for a one-liner
	n, m := len(s), len(sub)
	for i := 0; i+m <= n; i++ {
		if s[i:i+m] == sub {
			return i
		}
	}
	return -1
}
