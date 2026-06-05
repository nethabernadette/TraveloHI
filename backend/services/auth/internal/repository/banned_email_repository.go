package repository

import (
	"context"

	"github.com/travelohi/services/auth/internal/domain"
	"gorm.io/gorm"
)

type BannedEmailRepository interface {
	IsBanned(ctx context.Context, email string) (bool, error)
	// Add inserts an email into the banned_emails list. Idempotent on
	// duplicates (same email is fine to re-ban). Reason is free-text for
	// audit purposes — passed through but not enforced.
	Add(ctx context.Context, email, reason string) error
}

type bannedEmailRepository struct {
	db *gorm.DB
}

func NewBannedEmailRepository(db *gorm.DB) BannedEmailRepository {
	return &bannedEmailRepository{db: db}
}

func (r *bannedEmailRepository) IsBanned(ctx context.Context, email string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&domain.BannedEmail{}).Where("email = ?", email).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *bannedEmailRepository) Add(ctx context.Context, email, reason string) error {
	row := &domain.BannedEmail{Email: email, Reason: reason}
	// ON CONFLICT DO NOTHING — re-banning the same email is a no-op rather
	// than a unique-violation error.
	return r.db.WithContext(ctx).
		Where("email = ?", email).
		Attrs(row).
		FirstOrCreate(row).Error
}

