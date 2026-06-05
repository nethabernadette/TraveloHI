package repository

import (
	"context"
	"errors"
	"time"

	"github.com/travelohi/services/wallet/internal/domain"
	"gorm.io/gorm"
)

type CouponRepository interface {
	FindActive(ctx context.Context, code string) (*domain.Coupon, error)
	RedeemAtomically(ctx context.Context, code, userID string) (*domain.Coupon, error)
}

type couponRepository struct{ db *gorm.DB }

func NewCouponRepository(db *gorm.DB) CouponRepository { return &couponRepository{db: db} }

func (r *couponRepository) FindActive(ctx context.Context, code string) (*domain.Coupon, error) {
	var c domain.Coupon
	err := r.db.WithContext(ctx).Where("code = ?", code).First(&c).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if c.ExpiresAt != nil && c.ExpiresAt.Before(time.Now().UTC()) {
		return nil, ErrNotFound
	}
	if c.RedeemedCount >= c.MaxRedemptions {
		return nil, ErrNotFound
	}
	return &c, nil
}

// RedeemAtomically locks the coupon row, inserts the (code, user_id) redemption
// row, and increments the counter — all inside one transaction so a concurrent
// duplicate redemption either fails on the redemptions primary key or sees the
// already-incremented counter.
func (r *couponRepository) RedeemAtomically(ctx context.Context, code, userID string) (*domain.Coupon, error) {
	var redeemed *domain.Coupon
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var c domain.Coupon
		if err := tx.Set("gorm:query_option", "FOR UPDATE").Where("code = ?", code).First(&c).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}
		if c.ExpiresAt != nil && c.ExpiresAt.Before(time.Now().UTC()) {
			return ErrNotFound
		}
		if c.RedeemedCount >= c.MaxRedemptions {
			return ErrNotFound
		}

		red := domain.CouponRedemption{Code: code, UserID: userID, CreatedAt: time.Now().UTC()}
		if err := tx.Create(&red).Error; err != nil {
			// Duplicate primary key = same user already redeemed.
			return ErrDuplicate
		}
		if err := tx.Model(&c).Update("redeemed_count", c.RedeemedCount+1).Error; err != nil {
			return err
		}
		c.RedeemedCount++
		redeemed = &c
		return nil
	})
	if err != nil {
		return nil, err
	}
	return redeemed, nil
}
