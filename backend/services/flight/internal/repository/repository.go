package repository

import (
	"context"
	"errors"
	"time"

	"github.com/travelohi/backend/services/flight/internal/domain"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("not found")

type AirlineRepository interface {
	List(ctx context.Context) ([]domain.Airline, error)
	Insert(ctx context.Context, airline *domain.Airline) (*domain.Airline, error)
}

type AirportRepository interface {
	List(ctx context.Context) ([]domain.Airport, error)
}

type FlightRepository interface {
	FindByID(ctx context.Context, id string) (*domain.Flight, error)
	Search(ctx context.Context, query SearchQuery) ([]domain.Flight, int64, error)
	AvailableSeats(ctx context.Context, flightID string) (int, error)
}

type SeatRepository interface {
	ListByFlight(ctx context.Context, flightID string) ([]domain.Seat, error)
}

type LuggageRepository interface {
	ListByFlight(ctx context.Context, flightID string) ([]domain.LuggageAddon, error)
}

type PopularRepository interface {
	Top(ctx context.Context, limit int) ([]domain.PopularDestination, error)
}

type SearchQuery struct {
	OriginCode       string
	DestinationCode  string
	DepartureDate    string
	MaxTransits      int
	MinPrice         int64
	MaxPrice         int64
	Sort             string
	Page             int
	PageSize         int
}

type airlineRepository struct{ db *gorm.DB }
type airportRepository struct{ db *gorm.DB }
type flightRepository struct{ db *gorm.DB }
type seatRepository struct{ db *gorm.DB }
type luggageRepository struct{ db *gorm.DB }
type popularRepository struct{ db *gorm.DB }

func NewAirlineRepository(db *gorm.DB) AirlineRepository { return &airlineRepository{db: db} }
func NewAirportRepository(db *gorm.DB) AirportRepository { return &airportRepository{db: db} }
func NewFlightRepository(db *gorm.DB) FlightRepository   { return &flightRepository{db: db} }
func NewSeatRepository(db *gorm.DB) SeatRepository       { return &seatRepository{db: db} }
func NewLuggageRepository(db *gorm.DB) LuggageRepository { return &luggageRepository{db: db} }
func NewPopularRepository(db *gorm.DB) PopularRepository { return &popularRepository{db: db} }

func (repo *airlineRepository) List(ctx context.Context) ([]domain.Airline, error) {
	var out []domain.Airline
	err := repo.db.WithContext(ctx).Order("code ASC").Find(&out).Error
	return out, err
}

func (repo *airlineRepository) Insert(ctx context.Context, airline *domain.Airline) (*domain.Airline, error) {
	if err := repo.db.WithContext(ctx).Create(airline).Error; err != nil {
		return nil, err
	}
	return airline, nil
}

func (repo *airportRepository) List(ctx context.Context) ([]domain.Airport, error) {
	var out []domain.Airport
	err := repo.db.WithContext(ctx).Order("code ASC").Find(&out).Error
	return out, err
}

func (repo *flightRepository) FindByID(ctx context.Context, id string) (*domain.Flight, error) {
	var flight domain.Flight
	err := repo.db.WithContext(ctx).Preload("Airline").Preload("Origin").Preload("Dest").
		Where("id = ?", id).First(&flight).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &flight, nil
}

func (repo *flightRepository) Search(ctx context.Context, query SearchQuery) ([]domain.Flight, int64, error) {
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PageSize < 1 || query.PageSize > 200 {
		query.PageSize = 20
	}

	tx := repo.db.WithContext(ctx).Model(&domain.Flight{}).
		Joins("JOIN airports origin ON origin.id = flights.origin_airport_id").
		Joins("JOIN airports dest ON dest.id = flights.dest_airport_id")

	if query.OriginCode != "" {
		tx = tx.Where("origin.code = ?", query.OriginCode)
	}
	if query.DestinationCode != "" {
		tx = tx.Where("dest.code = ?", query.DestinationCode)
	}
	if query.DepartureDate != "" {
		if date, err := time.Parse("2006-01-02", query.DepartureDate); err == nil {
			start := date.UTC()
			end := start.Add(24 * time.Hour)
			tx = tx.Where("flights.departure_at >= ? AND flights.departure_at < ?", start, end)
		}
	}
	if query.MaxTransits >= 0 {
		tx = tx.Where("flights.transit_count <= ?", query.MaxTransits)
	}
	if query.MinPrice > 0 {
		tx = tx.Where("flights.base_price >= ?", query.MinPrice)
	}
	if query.MaxPrice > 0 {
		tx = tx.Where("flights.base_price <= ?", query.MaxPrice)
	}

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	switch query.Sort {
	case "price_asc":
		tx = tx.Order("flights.base_price ASC")
	case "price_desc":
		tx = tx.Order("flights.base_price DESC")
	case "duration_asc":
		tx = tx.Order("EXTRACT(EPOCH FROM (flights.arrival_at - flights.departure_at)) ASC")
	case "duration_desc":
		tx = tx.Order("EXTRACT(EPOCH FROM (flights.arrival_at - flights.departure_at)) DESC")
	case "transits_asc":
		tx = tx.Order("flights.transit_count ASC, flights.base_price ASC")
	case "depart_asc":
		tx = tx.Order("flights.departure_at ASC")
	default:
		tx = tx.Order("flights.departure_at ASC")
	}

	var rows []domain.Flight
	err := tx.Preload("Airline").Preload("Origin").Preload("Dest").
		Offset((query.Page - 1) * query.PageSize).Limit(query.PageSize).
		Select("flights.*").
		Find(&rows).Error
	return rows, total, err
}

func (repo *flightRepository) AvailableSeats(ctx context.Context, flightID string) (int, error) {
	var num int64
	err := repo.db.WithContext(ctx).Model(&domain.Seat{}).Where("flight_id = ? AND is_taken = false", flightID).Count(&num).Error
	return int(num), err
}

func (repo *seatRepository) ListByFlight(ctx context.Context, flightID string) ([]domain.Seat, error) {
	var out []domain.Seat
	err := repo.db.WithContext(ctx).Where("flight_id = ?", flightID).Order("\"row\" ASC, col ASC").Find(&out).Error
	return out, err
}

func (repo *luggageRepository) ListByFlight(ctx context.Context, flightID string) ([]domain.LuggageAddon, error) {
	var out []domain.LuggageAddon
	err := repo.db.WithContext(ctx).Where("flight_id = ?", flightID).Order("weight_kg ASC").Find(&out).Error
	return out, err
}

func (repo *popularRepository) Top(ctx context.Context, limit int) ([]domain.PopularDestination, error) {
	if limit <= 0 {
		limit = 5
	}
	var out []domain.PopularDestination
	err := repo.db.WithContext(ctx).Preload("Airport").Order("rank ASC").Limit(limit).Find(&out).Error
	return out, err
}
