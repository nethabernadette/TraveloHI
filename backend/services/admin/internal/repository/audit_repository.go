package repository

import (
	"context"

	"github.com/travelohi/services/admin/internal/domain"
	"gorm.io/gorm"
)

type AuditRepository interface {
	Insert(ctx context.Context, e *domain.AuditLog) error
	List(ctx context.Context, page, pageSize int) ([]domain.AuditLog, int64, error)
}

type auditRepository struct{ db *gorm.DB }

func NewAuditRepository(db *gorm.DB) AuditRepository { return &auditRepository{db: db} }

func (r *auditRepository) Insert(ctx context.Context, e *domain.AuditLog) error {
	return r.db.WithContext(ctx).Create(e).Error
}

func (r *auditRepository) List(ctx context.Context, page, pageSize int) ([]domain.AuditLog, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}
	var total int64
	if err := r.db.WithContext(ctx).Model(&domain.AuditLog{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var out []domain.AuditLog
	err := r.db.WithContext(ctx).Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&out).Error
	return out, total, err
}
