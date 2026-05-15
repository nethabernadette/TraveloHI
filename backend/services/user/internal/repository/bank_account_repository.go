package repository

import (
	"context"

	"github.com/travelohi/backend/services/user/internal/domain"
	"gorm.io/gorm"
)

type BankAccountRepository interface {
	Create(ctx context.Context, b *domain.BankAccount) error
	ListByUser(ctx context.Context, userID string) ([]domain.BankAccount, error)
	Delete(ctx context.Context, userID, id string) error
}

type bankAccountRepository struct {
	db *gorm.DB
}

func NewBankAccountRepository(db *gorm.DB) BankAccountRepository {
	return &bankAccountRepository{db: db}
}

func (repo *bankAccountRepository) Create(ctx context.Context, b *domain.BankAccount) error {
	return repo.db.WithContext(ctx).Create(b).Error
}

func (repo *bankAccountRepository) ListByUser(ctx context.Context, userID string) ([]domain.BankAccount, error) {
	var out []domain.BankAccount
	err := repo.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at ASC").Find(&out).Error
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (repo *bankAccountRepository) Delete(ctx context.Context, userID, id string) error {
	res := repo.db.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).Delete(&domain.BankAccount{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
