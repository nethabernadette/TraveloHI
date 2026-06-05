package repository

import (
	"context"

	"github.com/travelohi/services/search/internal/domain"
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

func (r *searchRepository) Insert(ctx context.Context, e *domain.SearchEvent) error {
	return r.db.WithContext(ctx).Create(e).Error
}

// Popular returns the top-N most frequent non-empty queries across all users.
// Spec calls for top-5 with periodic refresh — we read live; the service-layer
// Memcached cache absorbs the load and acts as the "periodic" refresh.
func (r *searchRepository) Popular(ctx context.Context, limit int) ([]PopularTerm, error) {
	if limit <= 0 {
		limit = 5
	}
	var out []PopularTerm
	err := r.db.WithContext(ctx).
		Table("search_events").
		Select("query, COUNT(*) AS count").
		Where("query <> ''").
		Group("query").
		Order("count DESC, query ASC").
		Limit(limit).
		Scan(&out).Error
	return out, err
}

// UserHistory returns the N most recent events for a user, deduplicated by query
// so re-searching the same term doesn't push older terms out of the window.
func (r *searchRepository) UserHistory(ctx context.Context, userID string, limit int) ([]domain.SearchEvent, error) {
	if limit <= 0 {
		limit = 3
	}
	var out []domain.SearchEvent
	err := r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT ON (query) id, user_id, query, kind, created_at
		FROM search_events
		WHERE user_id = ?
		ORDER BY query, created_at DESC
	`, userID).Scan(&out).Error
	if err != nil {
		return nil, err
	}
	// Reorder distinct-on rows by created_at DESC and cap at limit.
	if len(out) > 1 {
		// in-place insertion sort by CreatedAt desc; N is tiny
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
