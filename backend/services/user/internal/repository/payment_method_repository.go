package repository

import (
	"context"

	"github.com/travelohi/backend/services/user/internal/domain"
	"gorm.io/gorm"
)

type PaymentMethodRepository interface {
	Create(ctx context.Context, method *domain.PaymentMethod) error
	ListByUser(ctx context.Context, userID string) ([]domain.PaymentMethod, error)
	Delete(ctx context.Context, userID, id string) error
}

type paymentMethodRepository struct {
	db *gorm.DB
}

func NewPaymentMethodRepository(db *gorm.DB) PaymentMethodRepository {
	return &paymentMethodRepository{db: db}
}

func (repo *paymentMethodRepository) Create(ctx context.Context, method *domain.PaymentMethod) error {
	return repo.db.WithContext(ctx).Create(method).Error
}

func (repo *paymentMethodRepository) ListByUser(ctx context.Context, userID string) ([]domain.PaymentMethod, error) {
	var out []domain.PaymentMethod
	err := repo.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at ASC").Find(&out).Error
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (repo *paymentMethodRepository) Delete(ctx context.Context, userID, id string) error {
	res := repo.db.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).Delete(&domain.PaymentMethod{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

