package domain

import "time"

// LedgerEntry is the canonical, append-only record of every wallet movement.
// Balance is *derived* via SUM(credits) - SUM(debits) per user — there is no
// mutable "balance" column, so the system cannot drift out of sync with its
// audit trail.
type LedgerEntry struct {
	ID             string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID         string `gorm:"type:uuid;index;not null"`
	Kind           string `gorm:"type:text;not null"`            // "CREDIT" | "DEBIT"
	Amount         int64  `gorm:"not null"`                       // minor units, always positive
	Currency       string `gorm:"type:text;not null"`
	RefType        string `gorm:"type:text;not null"`            // INITIAL_GRANT | COUPON | BOOKING | PRIZE | REFUND | ADJUSTMENT
	RefID          string `gorm:"type:text"`
	IdempotencyKey string `gorm:"type:text;uniqueIndex;not null"` // safe retries
	Reason         string `gorm:"type:text"`
	CreatedAt      time.Time
}

func (LedgerEntry) TableName() string { return "ledger_entries" }

// Coupon is a redeemable code; one redemption per (code, user_id).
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

// CouponRedemption gives us the UNIQUE(code, user_id) guarantee the plan
// calls out — booking-service uses the same shape for promo_redemptions.
type CouponRedemption struct {
	Code      string    `gorm:"type:text;primaryKey"`
	UserID    string    `gorm:"type:uuid;primaryKey"`
	CreatedAt time.Time `gorm:"type:timestamptz;not null"`
}

func (CouponRedemption) TableName() string { return "coupon_redemptions" }
