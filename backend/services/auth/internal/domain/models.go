package domain

import "time"

type User struct {
	ID                         string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Email                      string    `gorm:"type:citext;uniqueIndex"`
	PasswordHash               string    `gorm:"type:text;not null"`
	Role                       string    `gorm:"type:text;not null;default:'user'"`
	IsBanned                   bool      `gorm:"not null;default:false"`
	// Accounts start UNACTIVATED. The default MUST be false: GORM omits a
	// zero-value bool on Create and lets the DB column default apply, so a
	// `default:true` here silently activated every new account (bypassing the
	// activation gate). Activation flips this to true (a non-zero value, always
	// written). The DB column default is also forced to false in cmd/main.go.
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

// SecurityQuestion is the catalog of questions a user picks from at registration
// and answers again during password reset. The catalog is seeded at service
// boot by cmd/main.go::seedSecurityQuestions via GORM FirstOrCreate.
type SecurityQuestion struct {
	ID   int    `gorm:"primaryKey"`
	Text string `gorm:"type:text;not null"`
}

func (SecurityQuestion) TableName() string { return "security_questions" }

// OTPCode persists a one-time code keyed by (email, purpose). The latest unused
// row per pair is the live one; verification flips Used=true and stores ResetToken
// so the follow-up ResetPassword RPC can consume it exactly once.
type OTPCode struct {
	ID         string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Email      string    `gorm:"type:citext;index"`
	Purpose    string    `gorm:"type:text;not null;index"` // "password_reset" | "activation"
	CodeHash   string    `gorm:"type:text;not null"`       // bcrypt of the 6-digit code
	ResetToken string    `gorm:"type:text"`                 // issued after VerifyOTP, consumed by ResetPassword
	ExpiresAt  time.Time `gorm:"type:timestamptz;not null"`
	Used       bool      `gorm:"not null;default:false"`
	CreatedAt  time.Time
}

func (OTPCode) TableName() string { return "otp_codes" }

// RefreshToken is server-side storage so we can revoke on Logout/single-session.
type RefreshToken struct {
	ID        string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID    string    `gorm:"type:uuid;index;not null"`
	TokenHash string    `gorm:"type:text;not null"` // sha256 of the opaque token (avoid storing plaintext)
	ExpiresAt time.Time `gorm:"type:timestamptz;not null"`
	Revoked   bool      `gorm:"not null;default:false"`
	CreatedAt time.Time
}

func (RefreshToken) TableName() string { return "refresh_tokens" }
