package repository

import (
	"context"

	"github.com/travelohi/backend/services/auth/internal/domain"
	"gorm.io/gorm"
)

type SecurityQuestionRepository interface {
	List(ctx context.Context) ([]domain.SecurityQuestion, error)
	FindByID(ctx context.Context, id int) (*domain.SecurityQuestion, error)
}

type securityQuestionRepository struct {
	db *gorm.DB
}

func NewSecurityQuestionRepository(db *gorm.DB) SecurityQuestionRepository {
	return &securityQuestionRepository{db: db}
}

func (repo *securityQuestionRepository) List(ctx context.Context) ([]domain.SecurityQuestion, error) {
	var out []domain.SecurityQuestion
	if err := repo.db.WithContext(ctx).Order("id ASC").Find(&out).Error;
	err != nil {
		return nil, err
	}
	return out, nil
}

func (repo *securityQuestionRepository) FindByID(ctx context.Context, id int) (*domain.SecurityQuestion, error) {
	var question domain.SecurityQuestion
	if err := repo.db.WithContext(ctx).Where("id = ?", id).First(&question).Error; err != nil {
		return nil, err
	}
	return &question, nil
}

