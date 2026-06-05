package domain

import "time"

// AuditLog records every admin mutation. Schema is intentionally generic —
// MetadataJSON is a free-form payload so future RPCs can record extra context
// without a migration.
type AuditLog struct {
	ID           string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	AdminUserID  string    `gorm:"type:uuid;index;not null"`
	Action       string    `gorm:"type:text;not null"`
	Target       string    `gorm:"type:text"`
	MetadataJSON string    `gorm:"type:text"`
	CreatedAt    time.Time `gorm:"type:timestamptz;not null;default:now()"`
}

func (AuditLog) TableName() string { return "admin_audit_log" }
