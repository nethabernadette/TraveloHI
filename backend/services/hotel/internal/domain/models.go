package domain

import "time"

type Hotel struct {
	ID          string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Name        string `gorm:"type:text;not null"`
	City        string `gorm:"type:text;index;not null"`
	Country     string `gorm:"type:text;not null"`
	// Street address shown on the detail page (distinct from city/country).
	Address     string `gorm:"type:text;not null;default:''"`
	Description string `gorm:"type:text"`
	StarRating  int    `gorm:"not null;default:3"`
	CreatedAt   time.Time
}

func (Hotel) TableName() string { return "hotels" }

// HotelImage stores either an external URL (seed data) or an uploaded byte
// payload (admin form). When Data is non-empty the consumer constructs a
// `data:<ContentType>;base64,...` URL on read so the frontend doesn't need an
// extra fetch.
type HotelImage struct {
	ID          string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	HotelID     string `gorm:"type:uuid;index;not null"`
	URL         string `gorm:"type:text;not null;default:''"`
	Data        []byte `gorm:"type:bytea"`
	ContentType string `gorm:"type:text;not null;default:''"`
	Position    int    `gorm:"not null;default:0"`
}

func (HotelImage) TableName() string { return "hotel_images" }

type RoomType struct {
	ID         string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	HotelID    string `gorm:"type:uuid;index;not null"`
	Name       string `gorm:"type:text;not null"`
	Capacity   int    `gorm:"not null;default:2"`
	BasePrice  int64  `gorm:"not null"`            // minor units / night
	Currency   string `gorm:"type:text;not null;default:'USD'"`
	TotalRooms int    `gorm:"not null;default:10"`
	// Comma-separated room amenities (e.g. "Non-smoking, Free water, Bathtub").
	// Stored as one column; split into a list at the proto boundary.
	RoomFacilities string `gorm:"type:text;not null;default:''"`
}

func (RoomType) TableName() string { return "room_types" }

type Facility struct {
	ID   string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Name string `gorm:"type:text;uniqueIndex;not null"`
	Icon string `gorm:"type:text"`
}

func (Facility) TableName() string { return "facilities" }

type HotelFacility struct {
	HotelID    string `gorm:"type:uuid;primaryKey"`
	FacilityID string `gorm:"type:uuid;primaryKey"`
}

func (HotelFacility) TableName() string { return "hotel_facilities" }

// Review carries the 4-dimensional ratings the spec requires. UserID is stored
// for moderation; the handler strips it when Anonymous=true so consumers never
// see who wrote anonymous reviews.
type Review struct {
	ID      string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	HotelID string `gorm:"type:uuid;index;not null"`
	UserID  string `gorm:"type:uuid;index;not null"`
	// OrderItemID ties a review to the exact booked stay it came from. Stored
	// as text so legacy/seed reviews (no booking) can keep an empty value; a
	// PARTIAL unique index (created in cmd/main.go, WHERE order_item_id <> '')
	// enforces "one review per booking item" without colliding on the empty
	// seed rows. The service also checks before inserting for a friendly error.
	OrderItemID       string `gorm:"type:text;index"`
	Anonymous         bool   `gorm:"not null;default:false"`
	RatingCleanliness int    `gorm:"not null"` // 1..5
	RatingComfort     int    `gorm:"not null"`
	RatingLocation    int    `gorm:"not null"`
	RatingService     int    `gorm:"not null"`
	Comment           string `gorm:"type:text"`
	CreatedAt         time.Time
}

func (Review) TableName() string { return "reviews" }

type Availability struct {
	RoomTypeID     string    `gorm:"type:uuid;primaryKey;index"`
	Date           time.Time `gorm:"type:date;primaryKey"`
	AvailableCount int       `gorm:"not null;default:0"`
}

func (Availability) TableName() string { return "availabilities" }
