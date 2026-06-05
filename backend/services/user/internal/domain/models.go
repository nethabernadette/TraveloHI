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


	AvatarData             []byte `gorm:"type:bytea"`
	AvatarContentType      string `gorm:"type:text"`
	SubscribedToNewsletter bool   `gorm:"not null;default:false"`
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

func (Profile) TableName() string { return "profiles" }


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


type BankAccount struct {
	ID           string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID       string `gorm:"type:uuid;index;not null"`
	BankName     string `gorm:"type:text;not null"`
	HolderName   string `gorm:"type:text;not null"`
	AccountLast4 string `gorm:"type:text;not null"`
	CreatedAt    time.Time
}

func (BankAccount) TableName() string { return "bank_accounts" }
