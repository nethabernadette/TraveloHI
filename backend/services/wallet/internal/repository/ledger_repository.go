package repository

import (
	"context"
	"errors"

	"github.com/travelohi/backend/services/wallet/internal/domain"
	"gorm.io/gorm"
)

var (
	ErrNotFound  = errors.New("not found")
	ErrDuplicate = errors.New("duplicate idempotency_key")
)

type LedgerRepository interface {
	Create(ctx context.Context, entry *domain.LedgerEntry) error
	FindByIdempotencyKey(ctx context.Context, key string) (*domain.LedgerEntry, error)
	BalanceFor(ctx context.Context, userID, currency string) (int64, error)
	ListForUser(ctx context.Context, userID string, page, pageSize int) ([]domain.LedgerEntry, int64, error)
}

type ledgerRepository struct{ db *gorm.DB }

func NewLedgerRepository(db *gorm.DB) LedgerRepository { return &ledgerRepository{db: db} }

func (repo *ledgerRepository) Create(ctx context.Context, entry *domain.LedgerEntry) error {
	if err := repo.db.WithContext(ctx).Create(entry).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) || containsAny(err.Error(), "duplicate key", "unique constraint") {
			return ErrDuplicate
		}
		return err
	}
	return nil
}

func (repo *ledgerRepository) FindByIdempotencyKey(ctx context.Context, key string) (*domain.LedgerEntry, error) {
	var entry domain.LedgerEntry
	if err := repo.db.WithContext(ctx).Where("idempotency_key = ?", key).First(&entry).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &entry, nil
}

func (repo *ledgerRepository) BalanceFor(ctx context.Context, userID, currency string) (int64, error) {
	type row struct{ Amount int64 }
	var out row
	query := repo.db.WithContext(ctx).
		Table("ledger_entries").
		Select("COALESCE(SUM(CASE WHEN kind = 'CREDIT' THEN amount ELSE -amount END), 0) AS amount").
		Where("user_id = ? AND currency = ?", userID, currency)
	if err := query.Scan(&out).Error; err != nil {
		return 0, err
	}
	return out.Amount, nil
}

func (repo *ledgerRepository) ListForUser(ctx context.Context, userID string, page, pageSize int) ([]domain.LedgerEntry, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}
	var total int64
	if err := repo.db.WithContext(ctx).Model(&domain.LedgerEntry{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var out []domain.LedgerEntry
	err := repo.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&out).Error
	return out, total, err
}

func containsAny(text string, subs ...string) bool {
	for _, sub := range subs {
		if len(sub) > 0 && indexOf(text, sub) >= 0 {
			return true
		}
	}
	return false
}

func indexOf(text, sub string) int {
	n, m := len(text), len(sub)
	for i := 0; i+m <= n; i++ {
		if text[i:i+m] == sub {
			return i
		}
	}
	return -1
}
