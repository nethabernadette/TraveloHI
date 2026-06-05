package domain

import "time"


type Cart struct {
	UserID    string `gorm:"type:uuid;primaryKey"`
	PromoCode string `gorm:"type:text"`
	Currency  string `gorm:"type:text;not null;default:'USD'"`
	UpdatedAt time.Time
	CreatedAt time.Time
}

func (Cart) TableName() string { return "carts" }


type CartItem struct {
	ID           string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID       string `gorm:"type:uuid;index;not null"`
	Kind         string `gorm:"type:text;not null"`        
	RefID        string `gorm:"type:text;not null"`        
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


type PromoCode struct {
	Code           string `gorm:"type:text;primaryKey"`
	DiscountAmount int64  `gorm:"not null"` 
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
