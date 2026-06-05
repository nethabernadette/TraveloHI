package repository

import (
	"context"
	"errors"
	"time"

	"github.com/travelohi/services/auth/internal/domain"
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

// Upsert enforces a single active session per user by replacing any prior JTI.
func (r *sessionRepository) Upsert(ctx context.Context, userID, jti string) error {
	s := domain.ActiveSession{UserID: userID, JTI: jti, IssuedAt: time.Now().UTC()}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"jti", "issued_at"}),
	}).Create(&s).Error
}

func (r *sessionRepository) Get(ctx context.Context, userID string) (*domain.ActiveSession, error) {
	var s domain.ActiveSession
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&s).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &s, nil
}

func (r *sessionRepository) Delete(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&domain.ActiveSession{}).Error
}
