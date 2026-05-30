package repository

import (
	"context"
	"time"

	"github.com/travelohi/backend/services/game/internal/domain"
	"gorm.io/gorm"
)

type MatchRepository interface {
	Create(ctx context.Context, m *domain.Match) error
	Finish(ctx context.Context, id, winnerUserID, status string, prize int64, endedAt time.Time) error
}

type PlayLogRepository interface {
	Record(ctx context.Context, userID string) error
	CountSince(ctx context.Context, userID string, since time.Time) (int, error)
}

type matchRepository struct{ db *gorm.DB }
type playLogRepository struct{ db *gorm.DB }

func NewMatchRepository(db *gorm.DB) MatchRepository       { return &matchRepository{db: db} }
func NewPlayLogRepository(db *gorm.DB) PlayLogRepository   { return &playLogRepository{db: db} }

func (r *matchRepository) Create(ctx context.Context, m *domain.Match) error {
	return r.db.WithContext(ctx).Create(m).Error
}

func (r *matchRepository) Finish(ctx context.Context, id, winnerUserID, status string, prize int64, endedAt time.Time) error {
	updates := map[string]any{
		"status":       status,
		"prize_amount": prize,
		"ended_at":     endedAt,
	}
	// uuid column rejects empty strings; on a draw we set NULL instead.
	if winnerUserID == "" {
		updates["winner_user_id"] = gorm.Expr("NULL")
	} else {
		updates["winner_user_id"] = winnerUserID
	}
	return r.db.WithContext(ctx).Model(&domain.Match{}).Where("id = ?", id).Updates(updates).Error
}

func (r *playLogRepository) Record(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).Create(&domain.PlayLog{UserID: userID, CreatedAt: time.Now().UTC()}).Error
}

func (r *playLogRepository) CountSince(ctx context.Context, userID string, since time.Time) (int, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&domain.PlayLog{}).
		Where("user_id = ? AND created_at >= ?", userID, since).
		Count(&n).Error
	return int(n), err
}
