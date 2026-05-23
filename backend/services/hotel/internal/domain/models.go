package domain

import "time"

type Hotel struct {
	ID          string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Name        string `gorm:"type:text;not null"`
	City        string `gorm:"type:text;index;not null"`
	Country     string `gorm:"type:text;not null"`
	Address     string `gorm:"type:text;not null;default:''"`
	Description string `gorm:"type:text"`
	StarRating  int    `gorm:"not null;default:3"`
	CreatedAt   time.Time
}

func (Hotel) TableName() string { return "hotels" }

type HotelImage struct {
	ID          string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	HotelID     string `gorm:"type:uuid;index;not null"`
	URL         string `gorm:"type:text;not null;default:''"`
	Data        []byte `gorm:"type:bytea"`
	ContentType string `gorm:"type:text;not null;default:''"`
	Position    int    `gorm:"not null;default:0"`
}

func (HotelImage) TableName() string { 
	return "hotel_images" 
}

type RoomType struct {
	ID         string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	HotelID    string `gorm:"type:uuid;index;not null"`
	Name       string `gorm:"type:text;not null"`
	Capacity   int    `gorm:"not null;default:2"`
	BasePrice  int64  `gorm:"not null"`
	Currency   string `gorm:"type:text;not null;default:'USD'"`
	TotalRooms int    `gorm:"not null;default:10"`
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

type Review struct {
	ID                string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	HotelID           string `gorm:"type:uuid;index;not null"`
	UserID            string `gorm:"type:uuid;index;not null"`
	OrderItemID       string `gorm:"type:text;index"`
	Anonymous         bool   `gorm:"not null;default:false"`
	RatingCleanliness int    `gorm:"not null"`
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
