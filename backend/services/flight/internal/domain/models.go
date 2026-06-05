package domain

import "time"


type Airline struct {
	ID              string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Code            string `gorm:"type:text;uniqueIndex;not null"` 
	Name            string `gorm:"type:text;not null"`
	LogoURL         string `gorm:"type:text;not null;default:''"`
	LogoData        []byte `gorm:"type:bytea"`
	LogoContentType string `gorm:"type:text;not null;default:''"`
}

func (Airline) TableName() string { return "airlines" }

type Airport struct {
	ID      string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Code    string `gorm:"type:text;uniqueIndex;not null"` 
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
	BasePrice         int64  `gorm:"not null"`     
	Currency          string `gorm:"type:text;not null;default:'USD'"`
	TotalSeats        int    `gorm:"not null"`

	Airline Airline `gorm:"foreignKey:AirlineID;references:ID"`
	Origin  Airport `gorm:"foreignKey:OriginAirportID;references:ID"`
	Dest    Airport `gorm:"foreignKey:DestAirportID;references:ID"`
}

func (Flight) TableName() string { return "flights" }


type Seat struct {
	ID         string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	FlightID   string `gorm:"type:uuid;index;not null"`
	Row        int    `gorm:"not null"`
	Col        string `gorm:"type:text;not null"`
	Class      string `gorm:"type:text;not null"` 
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


type PopularDestination struct {
	AirportID string `gorm:"type:uuid;primaryKey"`
	Rank      int    `gorm:"not null"`

	Airport Airport `gorm:"foreignKey:AirportID;references:ID"`
}

func (PopularDestination) TableName() string { return "popular_destinations" }
