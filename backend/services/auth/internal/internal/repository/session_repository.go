package repository

import (
	"context"
	"errors"
	"time"

	"github.com/travelohi/services/auth/internal/internal/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type SessionRepository interface {
	Upsert(ctx context.Context, userID, jti string) error
	Get(ctx context.Context, userID string) (*domain.ActiveSession, error)
	Delete(ctx context.Context, userID string) error
}

type sessionRepository struct {
	db *gorm.DB
}

func NewSessionRepository(db *gorm.DB) SessionRepository {
	return &sessionRepository{db: db}
}

func (repo *sessionRepository) Upsert(ctx context.Context, userID, jti string) error {
	session := domain.ActiveSession{
		UserID: userID, 
		JTI: jti, 
		IssuedAt: time.Now().UTC(),
	}

	return repo.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"jti", "issued_at"}),
	}).Create(&session).Error
}

func (repo *sessionRepository) Get(ctx context.Context, userID string) (*domain.ActiveSession, error) {
	var session domain.ActiveSession
	if err := repo.db.WithContext(ctx).Where("user_id = ?", userID).First(&session).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &session, nil
}

func (repo *sessionRepository) Delete(ctx context.Context, userID string) error {
	return repo.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&domain.ActiveSession{}).Error
}
