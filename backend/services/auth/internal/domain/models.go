package domain

import "time"

type User struct {
	ID                         string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Email                      string    `gorm:"type:citext;uniqueIndex"`
	PasswordHash               string    `gorm:"type:text;not null"`
	Role                       string    `gorm:"type:text;not null;default:'user'"`
	IsBanned                   bool      `gorm:"not null;default:false"`
	IsActivated                bool      `gorm:"not null;default:false"`
	SecurityQuestionID         int       `gorm:"not null;default:0"`
	SecurityQuestionAnswerHash string    `gorm:"type:text"`
	CreatedAt                  time.Time
	UpdatedAt                  time.Time
}

func (User) TableName() string { return "users" }

type ActiveSession struct {
	UserID   string    `gorm:"type:uuid;primaryKey"`
	JTI      string    `gorm:"type:uuid;not null"`
	IssuedAt time.Time `gorm:"type:timestamptz;not null"`
}

func (ActiveSession) TableName() string { return "active_sessions" }

type BannedEmail struct {
	Email     string    `gorm:"type:citext;primaryKey"`
	Reason    string    `gorm:"type:text"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

func (BannedEmail) TableName() string { return "banned_emails" }

type SecurityQuestion struct {
	ID   int    `gorm:"primaryKey"`
	Text string `gorm:"type:text;not null"`
}

func (SecurityQuestion) TableName() string { return "security_questions" }

type OTPCode struct {
	ID         string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Email      string    `gorm:"type:citext;index"`
	Purpose    string    `gorm:"type:text;not null;index"` 
	CodeHash   string    `gorm:"type:text;not null"`       
	ResetToken string    `gorm:"type:text"`                 
	ExpiresAt  time.Time `gorm:"type:timestamptz;not null"`
	Used       bool      `gorm:"not null;default:false"`
	CreatedAt  time.Time
}

func (OTPCode) TableName() string { return "otp_codes" }


type RefreshToken struct {
	ID        string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID    string    `gorm:"type:uuid;index;not null"`
	TokenHash string    `gorm:"type:text;not null"` 
	ExpiresAt time.Time `gorm:"type:timestamptz;not null"`
	Revoked   bool      `gorm:"not null;default:false"`
	CreatedAt time.Time
}

func (RefreshToken) TableName() string { return "refresh_tokens" }
