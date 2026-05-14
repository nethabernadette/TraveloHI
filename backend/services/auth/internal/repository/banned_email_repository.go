package repository

import (
	"context"

	"github.com/travelohi/backend/services/auth/internal/domain"
	"gorm.io/gorm"
)

type BannedEmailRepository interface {
	IsBanned(ctx context.Context, email string) (bool, error)
	Add(ctx context.Context, email, reason string) error
	Remove(ctx context.Context, email string) error
}

type bannedEmailRepository struct {
	db *gorm.DB
}

func NewBannedEmailRepository(db *gorm.DB) BannedEmailRepository {
	return &bannedEmailRepository{db: db}
}

func (repo *bannedEmailRepository) IsBanned(ctx context.Context, email string) (bool, error) {
	var count int64
	if err := repo.db.WithContext(ctx).Model(&domain.BannedEmail{}).Where("email = ?", email).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (repo *bannedEmailRepository) Add(ctx context.Context, email, reason string) error {
	row := &domain.BannedEmail{Email: email, Reason: reason}
	
	return repo.db.WithContext(ctx).Where("email = ?", email).Attrs(row).FirstOrCreate(row).Error
}

func (repo *bannedEmailRepository) Remove(ctx context.Context, email string) error {
	return repo.db.WithContext(ctx).Where("email = ?", email).Delete(&domain.BannedEmail{}).Error
}