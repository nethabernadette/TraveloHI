package repository

import (
	"context"
	"errors"
	"time"

	"github.com/travelohi/backend/services/auth/internal/domain"
	"gorm.io/gorm"
)

type OTPRepository interface {
	Create(ctx context.Context, otp *domain.OTPCode) error
	FindActive(ctx context.Context, email, purpose string) (*domain.OTPCode, error)
	FindByResetToken(ctx context.Context, email, purpose, token string) (*domain.OTPCode, error)
	MarkUsedWithToken(ctx context.Context, id, resetToken string) error
	MarkConsumed(ctx context.Context, id string) error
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

func (repo *otpRepository) FindActive(ctx context.Context, email, purpose string) (*domain.OTPCode, error) {
	var otp domain.OTPCode
	err := repo.db.WithContext(ctx).Where("email = ? AND purpose = ? AND used = false AND expires_at > ?", email, purpose, time.Now().UTC()).First(&otp).
	Order("created_at DESC").First(&otp).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &otp, nil
}

func (repo *otpRepository) FindByResetToken(ctx context.Context, email, purpose, token string) (*domain.OTPCode, error) {
	var otp domain.OTPCode
	err := repo.db.WithContext(ctx).Where("email = ? AND purpose = ? AND reset_token = ? AND used = true", email, purpose, token).First(&otp).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &otp, nil
}

func (repo *otpRepository) MarkUsedWithToken(ctx context.Context, id, resetToken string) error {
	return repo.db.WithContext(ctx).Model(&domain.OTPCode{}).Where("id = ?", id).Updates(map[string]any{"used": true, "reset_token": resetToken}).Error
}

func (repo *otpRepository) MarkConsumed(ctx context.Context, id string) error {
	return repo.db.WithContext(ctx).Model(&domain.OTPCode{}).Where("id = ?", id).Update("reset_token", "").Error
}