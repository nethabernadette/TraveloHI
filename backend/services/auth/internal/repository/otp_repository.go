package repository

import (
	"context"
	"errors"
	"time"

	"github.com/travelohi/services/auth/internal/domain"
	"gorm.io/gorm"
)

type OTPRepository interface {
	Create(ctx context.Context, o *domain.OTPCode) error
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

func (r *otpRepository) Create(ctx context.Context, o *domain.OTPCode) error {
	return r.db.WithContext(ctx).Create(o).Error
}

// FindActive returns the most recent unexpired, unused OTP for (email, purpose).
func (r *otpRepository) FindActive(ctx context.Context, email, purpose string) (*domain.OTPCode, error) {
	var o domain.OTPCode
	err := r.db.WithContext(ctx).
		Where("email = ? AND purpose = ? AND used = false AND expires_at > ?", email, purpose, time.Now().UTC()).
		Order("created_at DESC").
		First(&o).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &o, nil
}

func (r *otpRepository) FindByResetToken(ctx context.Context, email, purpose, token string) (*domain.OTPCode, error) {
	var o domain.OTPCode
	err := r.db.WithContext(ctx).
		Where("email = ? AND purpose = ? AND reset_token = ? AND used = true", email, purpose, token).
		First(&o).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &o, nil
}

// MarkUsedWithToken flips Used=true and stores the reset token in one update
// so a subsequent ResetPassword can locate this row exactly once.
func (r *otpRepository) MarkUsedWithToken(ctx context.Context, id, resetToken string) error {
	return r.db.WithContext(ctx).
		Model(&domain.OTPCode{}).
		Where("id = ?", id).
		Updates(map[string]any{"used": true, "reset_token": resetToken}).Error
}

// MarkConsumed nulls the reset token so it cannot be replayed.
func (r *otpRepository) MarkConsumed(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Model(&domain.OTPCode{}).
		Where("id = ?", id).
		Update("reset_token", "").Error
}
