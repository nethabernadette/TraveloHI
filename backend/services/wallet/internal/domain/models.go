package domain

import "time"


type LedgerEntry struct {
	ID             string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID         string `gorm:"type:uuid;index;not null"`
	Kind           string `gorm:"type:text;not null"`            
	Amount         int64  `gorm:"not null"`                       
	Currency       string `gorm:"type:text;not null"`
	RefType        string `gorm:"type:text;not null"`            
	RefID          string `gorm:"type:text"`
	IdempotencyKey string `gorm:"type:text;uniqueIndex;not null"` 
	Reason         string `gorm:"type:text"`
	CreatedAt      time.Time
}

func (LedgerEntry) TableName() string { return "ledger_entries" }


type Coupon struct {
	Code           string `gorm:"primaryKey;type:text"`
	Amount         int64  `gorm:"not null"`
	Currency       string `gorm:"type:text;not null"`
	MaxRedemptions int    `gorm:"not null;default:1"`
	RedeemedCount  int    `gorm:"not null;default:0"`
	ExpiresAt      *time.Time
	CreatedAt      time.Time
}

func (Coupon) TableName() string { return "coupons" }


type CouponRedemption struct {
	Code      string    `gorm:"type:text;primaryKey"`
	UserID    string    `gorm:"type:uuid;primaryKey"`
	CreatedAt time.Time `gorm:"type:timestamptz;not null"`
}

func (CouponRedemption) TableName() string { return "coupon_redemptions" }
