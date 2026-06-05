package domain

import "time"

type Profile struct {
	UserID    string     `gorm:"type:uuid;primaryKey"`
	Email     string     `gorm:"type:citext"`
	FirstName string     `gorm:"type:text"`
	LastName  string     `gorm:"type:text"`
	DOB       *time.Time `gorm:"type:date"`
	Gender    string     `gorm:"type:text"`
	Phone     string     `gorm:"type:text"`
	Address   string     `gorm:"type:text"`
	// Avatar lives in Postgres as a bytea column so we don't depend on a
	// host-mounted filesystem or external object store. The content type is
	// kept alongside so the response can carry exactly what the client needs
	// to build a `data:<mime>;base64,...` URL.
	AvatarData             []byte `gorm:"type:bytea"`
	AvatarContentType      string `gorm:"type:text"`
	SubscribedToNewsletter bool   `gorm:"not null;default:false"`
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

func (Profile) TableName() string { return "profiles" }

// PaymentMethod stores only PSP-safe attributes: brand + last4 + an opaque
// PSP token. The raw PAN never reaches Postgres — Add hashes it client-side
// in the service layer's mock tokenizer and discards it before persistence.
type PaymentMethod struct {
	ID         string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID     string `gorm:"type:uuid;index;not null"`
	Brand      string `gorm:"type:text;not null"`
	Last4      string `gorm:"type:text;not null"`
	HolderName string `gorm:"type:text"`
	ExpMonth   int    `gorm:"not null"`
	ExpYear    int    `gorm:"not null"`
	PSPToken   string `gorm:"type:text;not null"`
	CreatedAt  time.Time
}

func (PaymentMethod) TableName() string { return "payment_methods" }

// BankAccount stores masked bank-account details. Same defensive shape as
// PaymentMethod — the full account number never reaches Postgres; we extract
// the last 4 digits in the service layer and discard the rest.
type BankAccount struct {
	ID           string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID       string `gorm:"type:uuid;index;not null"`
	BankName     string `gorm:"type:text;not null"`
	HolderName   string `gorm:"type:text;not null"`
	AccountLast4 string `gorm:"type:text;not null"`
	CreatedAt    time.Time
}

func (BankAccount) TableName() string { return "bank_accounts" }
