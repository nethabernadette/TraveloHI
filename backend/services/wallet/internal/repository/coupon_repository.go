package repository

import (
	"context"
	"errors"
	"time"

	"github.com/travelohi/backend/services/wallet/internal/domain"
	"gorm.io/gorm"
)

type CouponRepository interface {
	FindActive(ctx context.Context, code string) (*domain.Coupon, error)
	RedeemAtomically(ctx context.Context, code, userID string) (*domain.Coupon, error)
}

type couponRepository struct{ db *gorm.DB }

func NewCouponRepository(db *gorm.DB) CouponRepository { return &couponRepository{db: db} }

func (repo *couponRepository) FindActive(ctx context.Context, code string) (*domain.Coupon, error) {
	var coupon domain.Coupon
	err := repo.db.WithContext(ctx).Where("code = ?", code).First(&coupon).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if coupon.ExpiresAt != nil && coupon.ExpiresAt.Before(time.Now().UTC()) {
		return nil, ErrNotFound
	}
	if coupon.RedeemedCount >= coupon.MaxRedemptions {
		return nil, ErrNotFound
	}
	return &coupon, nil
}

func (repo *couponRepository) RedeemAtomically(ctx context.Context, code, userID string) (*domain.Coupon, error) {
	var redeemed *domain.Coupon
	err := repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var coupon domain.Coupon
		if err := tx.Set("gorm:query_option", "FOR UPDATE").Where("code = ?", code).First(&coupon).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}
		if coupon.ExpiresAt != nil && coupon.ExpiresAt.Before(time.Now().UTC()) {
			return ErrNotFound
		}
		if coupon.RedeemedCount >= coupon.MaxRedemptions {
			return ErrNotFound
		}

		red := domain.CouponRedemption{Code: code, UserID: userID, CreatedAt: time.Now().UTC()}
		if err := tx.Create(&red).Error; err != nil {
			return ErrDuplicate
		}
		if err := tx.Model(&coupon).Update("redeemed_count", coupon.RedeemedCount+1).Error; err != nil {
			return err
		}
		coupon.RedeemedCount++
		redeemed = &coupon
		return nil
	})
	if err != nil {
		return nil, err
	}
	return redeemed, nil
}
