package domain

import "time"

// Airline stores either an external logo URL (seed data) or an uploaded byte
// payload (admin form). Service-layer mapper rebuilds a `data:` URL on read
// when LogoData is present, so the proto's logo_url stays the only field the
// frontend needs to render.
type Airline struct {
	ID              string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Code            string `gorm:"type:text;uniqueIndex;not null"` // IATA, e.g. "GA"
	Name            string `gorm:"type:text;not null"`
	LogoURL         string `gorm:"type:text;not null;default:''"`
	LogoData        []byte `gorm:"type:bytea"`
	LogoContentType string `gorm:"type:text;not null;default:''"`
}

func (Airline) TableName() string { return "airlines" }

type Airport struct {
	ID      string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Code    string `gorm:"type:text;uniqueIndex;not null"` // IATA, e.g. "CGK"
	Name    string `gorm:"type:text;not null"`
	City    string `gorm:"type:text;not null"`
	Country string `gorm:"type:text;not null"`
}

func (Airport) TableName() string { return "airports" }

type Flight struct {
	ID                string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	AirlineID         string `gorm:"type:uuid;index;not null"`
	FlightNumber      string `gorm:"type:text;not null"`
	OriginAirportID   string `gorm:"type:uuid;index;not null"`
	DestAirportID     string `gorm:"type:uuid;index;not null"`
	DepartureAt       time.Time
	ArrivalAt         time.Time
	TransitCount      int    `gorm:"not null;default:0"`
	BasePrice         int64  `gorm:"not null"`     // minor units
	Currency          string `gorm:"type:text;not null;default:'USD'"`
	TotalSeats        int    `gorm:"not null"`

	Airline Airline `gorm:"foreignKey:AirlineID;references:ID"`
	Origin  Airport `gorm:"foreignKey:OriginAirportID;references:ID"`
	Dest    Airport `gorm:"foreignKey:DestAirportID;references:ID"`
}

func (Flight) TableName() string { return "flights" }

// SeatClass mirrors the proto enum's string form so storage stays human-readable.
type Seat struct {
	ID         string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	FlightID   string `gorm:"type:uuid;index;not null"`
	Row        int    `gorm:"not null"`
	Col        string `gorm:"type:text;not null"`
	Class      string `gorm:"type:text;not null"` // ECONOMY|BUSINESS|FIRST
	PriceAddon int64  `gorm:"not null"`
	IsTaken    bool   `gorm:"not null;default:false"`
}

func (Seat) TableName() string { return "seats" }

type LuggageAddon struct {
	ID       string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	FlightID string `gorm:"type:uuid;index;not null"`
	WeightKG int    `gorm:"not null"`
	Price    int64  `gorm:"not null"`
	Currency string `gorm:"type:text;not null;default:'USD'"`
}

func (LuggageAddon) TableName() string { return "luggage_addons" }

// PopularDestination is a small denormalized table refreshed periodically.
// For the test we seed it once; in production a cron / job would rebuild it.
type PopularDestination struct {
	AirportID string `gorm:"type:uuid;primaryKey"`
	Rank      int    `gorm:"not null"`

	Airport Airport `gorm:"foreignKey:AirportID;references:ID"`
}

func (PopularDestination) TableName() string { return "popular_destinations" }
