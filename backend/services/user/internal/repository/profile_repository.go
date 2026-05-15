package repository

import (
	"errors"

	"github.com/travelohi/backend/services/user/internal/domain"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("profile not found")

type ProfileRepository interface {
	Create(profile *domain.Profile) error
	FindByID(userID string) (*domain.Profile, error)
	FindByIDs(userIDs []string) ([]domain.Profile, error)
	Update(profile *domain.Profile) error
}

type profileRepository struct {
	db *gorm.DB
}

func NewProfileRepository(db *gorm.DB) ProfileRepository {
	return &profileRepository{db: db}
}

func (repo *profileRepository) Create(profile *domain.Profile) error {
	return repo.db.Create(profile).Error
}

func (repo *profileRepository) FindByID(userID string) (*domain.Profile, error) {
	var profile domain.Profile
	if err := repo.db.Where("user_id = ?", userID).First(&profile).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &profile, nil
}

func (repo *profileRepository) FindByIDs(userIDs []string) ([]domain.Profile, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}
	var out []domain.Profile
	if err := repo.db.Where("user_id IN ?", userIDs).Find(&out).Error; err != nil {
		return nil, err
	}
	return out, nil
}

func (repo *profileRepository) Update(profile *domain.Profile) error {
	return repo.db.Save(profile).Error
}
