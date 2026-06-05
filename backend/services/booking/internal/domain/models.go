package domain

import "time"

// Cart is per-user (one active row keyed by user_id). Items snapshot the
// catalog price + display label at add time so subsequent catalog edits
// don't silently change the cart cost.
type Cart struct {
	UserID    string `gorm:"type:uuid;primaryKey"`
	PromoCode string `gorm:"type:text"`
	Currency  string `gorm:"type:text;not null;default:'USD'"`
	UpdatedAt time.Time
	CreatedAt time.Time
}

func (Cart) TableName() string { return "carts" }

// CartItem is snapshot-priced. ExpiresAt is set to the flight's departure
// timestamp for FLIGHT items so we can mark expired carts; HOTEL items never
// expire pre-checkout.
//
// For HOTEL items the stay dates are persisted so the user can refresh the
// page and still see their picked check-in / check-out, and so price recompute
// (`unit_price = room.base_price × nights`) is server-authoritative.
type CartItem struct {
	ID           string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID       string `gorm:"type:uuid;index;not null"`
	Kind         string `gorm:"type:text;not null"`        // "FLIGHT" | "HOTEL"
	RefID        string `gorm:"type:text;not null"`        // flight_id / room_type_id
	DisplayName  string `gorm:"type:text;not null"`
	Quantity     int    `gorm:"not null;default:1"`
	UnitPrice    int64  `gorm:"not null"`
	Currency     string `gorm:"type:text;not null;default:'USD'"`
	ExpiresAt    *time.Time
	CheckInDate  *time.Time `gorm:"type:date"`
	CheckOutDate *time.Time `gorm:"type:date"`
	CreatedAt    time.Time
}

func (CartItem) TableName() string { return "cart_items" }

// PromoCode is admin-issued. UNIQUE(code, user_id) on PromoRedemption
// enforces one redemption per code per user (per the spec).
type PromoCode struct {
	Code           string `gorm:"type:text;primaryKey"`
	DiscountAmount int64  `gorm:"not null"` // minor units
	Currency       string `gorm:"type:text;not null;default:'USD'"`
	ExpiresAt      *time.Time
	MaxRedemptions int `gorm:"not null;default:1"`
	RedeemedCount  int `gorm:"not null;default:0"`
	CreatedAt      time.Time
}

func (PromoCode) TableName() string { return "promo_codes" }

type PromoRedemption struct {
	Code      string `gorm:"type:text;primaryKey"`
	UserID    string `gorm:"type:uuid;primaryKey"`
	OrderID   string `gorm:"type:uuid"`
	CreatedAt time.Time
}

func (PromoRedemption) TableName() string { return "promo_redemptions" }

// Order is what comes out of a successful Checkout. Status starts as PENDING,
// flips to CONFIRMED after wallet.Debit succeeds, EXPIRED if any item's
// expires_at passed at checkout time.
type Order struct {
	ID            string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID        string `gorm:"type:uuid;index;not null"`
	Status        string `gorm:"type:text;not null;default:'PENDING'"`
	PaymentMethod string `gorm:"type:text;not null"`
	PromoCode     string `gorm:"type:text"`
	Discount      int64  `gorm:"not null;default:0"`
	Subtotal      int64  `gorm:"not null"`
	Total         int64  `gorm:"not null"`
	Currency      string `gorm:"type:text;not null;default:'USD'"`
	CreatedAt     time.Time
	// Latest reservation moment across items (flight departure / hotel
	// check-out). Drives ongoing-vs-expired at query time, no status cron.
	ReservationDate *time.Time
}

func (Order) TableName() string { return "orders" }

type OrderItem struct {
	ID          string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	OrderID     string `gorm:"type:uuid;index;not null"`
	Kind        string `gorm:"type:text;not null"`
	RefID       string `gorm:"type:text;not null"`
	DisplayName string `gorm:"type:text;not null"`
	Quantity    int    `gorm:"not null"`
	UnitPrice   int64  `gorm:"not null"`
}

func (OrderItem) TableName() string { return "order_items" }
