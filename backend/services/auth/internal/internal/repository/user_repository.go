package repository

import (
	"context"
	"github.com/travelohi/services/auth/internal/internal/domain"
	"gorm.io/gorm"
	"errors"
)

var ErrNotFound = errors.New("not found")

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	Update(ctx context.Context, user *domain.User) error
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	FindByID(ctx context.Context, id string) (*domain.User, error)
	
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(databaseConnection *gorm.DB) UserRepository {
	return &userRepository{db: databaseConnection}
}

func (repo *userRepository) Create(ctx context.Context, user *domain.User) error {
	return repo.db.WithContext(ctx).Create(user).Error
}

func (repo *userRepository) Update(ctx context.Context, user *domain.User) error {
	return repo.db.WithContext(ctx).Save(user).Error
}

func (repo *userRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User
	if err := repo.db.WithContext(ctx).Where("email = ?", email).First(&user).Error; err != nil {
		// kalo ada error return error nya
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	// kalo ga ada error return user nya
	return &user, nil
}

func (repo *userRepository) FindByID(ctx context.Context, id string) (*domain.User, error) {
	var user domain.User
	if err := repo.db.WithContext(ctx).Where("id = ?", id).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &user, nil
}