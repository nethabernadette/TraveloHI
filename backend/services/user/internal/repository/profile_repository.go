package repository

import (
	"errors"

	"github.com/travelohi/services/user/internal/domain"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("profile not found")

type ProfileRepository interface {
	Create(p *domain.Profile) error
	FindByID(userID string) (*domain.Profile, error)
	FindByIDs(userIDs []string) ([]domain.Profile, error)
	Update(p *domain.Profile) error
}

type profileRepository struct {
	db *gorm.DB
}

func NewProfileRepository(db *gorm.DB) ProfileRepository {
	return &profileRepository{db: db}
}

func (r *profileRepository) Create(p *domain.Profile) error {
	return r.db.Create(p).Error
}

func (r *profileRepository) FindByID(userID string) (*domain.Profile, error) {
	var p domain.Profile
	if err := r.db.Where("user_id = ?", userID).First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &p, nil
}

// FindByIDs is the batch lookup used by cross-service callers (chat-service
// pulls profiles for the admin conversation list). Missing IDs are simply
// absent from the result — caller is expected to handle that.
func (r *profileRepository) FindByIDs(userIDs []string) ([]domain.Profile, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}
	var out []domain.Profile
	if err := r.db.Where("user_id IN ?", userIDs).Find(&out).Error; err != nil {
		return nil, err
	}
	return out, nil
}

func (r *profileRepository) Update(p *domain.Profile) error {
	return r.db.Save(p).Error
}
