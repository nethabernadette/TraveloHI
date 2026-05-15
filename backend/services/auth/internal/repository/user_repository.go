package repository

import (
	"context"
	"github.com/travelohi/backend/services/auth/internal/domain"
	"gorm.io/gorm"
	"errors"
)

var ErrNotFound = errors.New("not found")

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	Update(ctx context.Context, user *domain.User) error
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	FindByID(ctx context.Context, id string) (*domain.User, error)
	List(ctx context.Context, emailContains string, page, pageSize int) ([]domain.User, int64, error)
	SetBanned(ctx context.Context, id string, banned bool) error
	SetRole(ctx context.Context, id, role string) error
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

func (repo *userRepository) List(ctx context.Context, emailContains string, page, pageSize int) ([]domain.User, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}

	query := repo.db.WithContext(ctx).Model(&domain.User{})
	if emailContains != "" {
		query = query.Where("email ILIKE ?", "%"+emailContains+"%")
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var out []domain.User
	err := query.Order("created_at ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&out).Error
	return out, total, err
}

func (repo *userRepository) SetBanned(ctx context.Context, id string, banned bool) error {
	result := repo.db.WithContext(ctx).Model(&domain.User{}).Where("id = ?", id).Update("is_banned", banned)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (repo *userRepository) SetRole(ctx context.Context, id, role string) error {
	result := repo.db.WithContext(ctx).Model(&domain.User{}).Where("id = ?", id).Update("role", role)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}