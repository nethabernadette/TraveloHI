package repository

import (
	"context"

	"github.com/travelohi/services/auth/internal/internal/domain"
	"gorm.io/gorm"
)

type OTPRepository interface {
	Create(ctx context.Context, otp *domain.OTPCode) error
}

type otpRepository struct {
	db *gorm.DB
}

func NewOTPRepository(db *gorm.DB) OTPRepository {
	return &otpRepository{db: db}
}

func (repo *otpRepository) Create(ctx context.Context, otp *domain.OTPCode) error {
	return repo.db.WithContext(ctx).Create(otp).Error
}