package repository

import (
	"context"

	"github.com/travelohi/backend/services/search/internal/domain"
	"gorm.io/gorm"
)

type SearchRepository interface {
	Insert(ctx context.Context, e *domain.SearchEvent) error
	Popular(ctx context.Context, limit int) ([]PopularTerm, error)
	UserHistory(ctx context.Context, userID string, limit int) ([]domain.SearchEvent, error)
}

type PopularTerm struct {
	Query string
	Count int
}

type searchRepository struct{ db *gorm.DB }

func NewSearchRepository(db *gorm.DB) SearchRepository { return &searchRepository{db: db} }

func (repo *searchRepository) Insert(ctx context.Context, event *domain.SearchEvent) error {
	return repo.db.WithContext(ctx).Create(event).Error
}

func (repo *searchRepository) Popular(ctx context.Context, limit int) ([]PopularTerm, error) {
	if limit <= 0 {
		limit = 5
	}
	var out []PopularTerm
	err := repo.db.WithContext(ctx).
		Table("search_events").
		Select("query, COUNT(*) AS count").
		Where("query <> ''").
		Group("query").
		Order("count DESC, query ASC").
		Limit(limit).
		Scan(&out).Error
	return out, err
}

func (repo *searchRepository) UserHistory(ctx context.Context, userID string, limit int) ([]domain.SearchEvent, error) {
	if limit <= 0 {
		limit = 3
	}
	var out []domain.SearchEvent
	err := repo.db.WithContext(ctx).Raw(`
		SELECT DISTINCT ON (query) id, user_id, query, kind, created_at
		FROM search_events
		WHERE user_id = ?
		ORDER BY query, created_at DESC
	`, userID).Scan(&out).Error
	if err != nil {
		return nil, err
	}
	if len(out) > 1 {
		for i := 1; i < len(out); i++ {
			for j := i; j > 0 && out[j-1].CreatedAt.Before(out[j].CreatedAt); j-- {
				out[j-1], out[j] = out[j], out[j-1]
			}
		}
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}
