package repository

import (
	"context"

	"github.com/travelohi/services/auth/internal/domain"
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

func (r *securityQuestionRepository) List(ctx context.Context) ([]domain.SecurityQuestion, error) {
	var out []domain.SecurityQuestion
	if err := r.db.WithContext(ctx).Order("id ASC").Find(&out).Error; err != nil {
		return nil, err
	}
	return out, nil
}

func (r *securityQuestionRepository) FindByID(ctx context.Context, id int) (*domain.SecurityQuestion, error) {
	var q domain.SecurityQuestion
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&q).Error; err != nil {
		return nil, err
	}
	return &q, nil
}
