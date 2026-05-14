package repository

import (
	"context"
	"errors"
	"time"

	"github.com/travelohi/backend/services/auth/internal/domain"
	"gorm.io/gorm"
)

type RefreshTokenRepository interface {
	Create(ctx context.Context, token *domain.RefreshToken) error
	FindByHash(ctx context.Context, hash string) (*domain.RefreshToken, error)
	Revoke(ctx context.Context, id string) error
	RevokeAllForUser(ctx context.Context, userID string) error
}

type refreshTokenRepository struct {
	db *gorm.DB
}

func NewRefreshTokenRepository(db *gorm.DB) RefreshTokenRepository {
	return &refreshTokenRepository{db: db}
}

func (repo *refreshTokenRepository) Create(ctx context.Context, token *domain.RefreshToken) error {
	return repo.db.WithContext(ctx).Create(token).Error
}

func (repo *refreshTokenRepository) FindByHash(ctx context.Context, hash string) (*domain.RefreshToken, error) {
	var token domain.RefreshToken
	err := repo.db.WithContext(ctx).Where("token_hash = ? AND revoked = false AND expires_at > ?", hash, time.Now().UTC()).First(&token).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &token, nil
}

func (repo *refreshTokenRepository) Revoke(ctx context.Context, userID string) error {
	return repo.db.WithContext(ctx).Model(&domain.RefreshToken{}).Where("user_id = ? AND revoked = false", userID).Update("revoked", true).Error
}

func (repo *refreshTokenRepository) RevokeAllForUser(ctx context.Context, userID string) error {
	return repo.db.WithContext(ctx).Model(&domain.RefreshToken{}).Where("user_id = ? AND revoked = false", userID).Update("revoked", true).Error
}