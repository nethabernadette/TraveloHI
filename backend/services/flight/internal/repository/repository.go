package repository

import (
	"context"
	"errors"
	"time"

	"github.com/travelohi/services/flight/internal/domain"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("not found")

type AirlineRepository interface {
	List(ctx context.Context) ([]domain.Airline, error)
	Insert(ctx context.Context, a *domain.Airline) (*domain.Airline, error)
}

type AirportRepository interface {
	List(ctx context.Context) ([]domain.Airport, error)
}

type FlightRepository interface {
	FindByID(ctx context.Context, id string) (*domain.Flight, error)
	Search(ctx context.Context, q SearchQuery) ([]domain.Flight, int64, error)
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

// SearchQuery captures the filter+sort+pagination we expose to grpcurl + the
// upcoming search-service. All fields are optional; zero values mean unbounded.
type SearchQuery struct {
	OriginCode       string
	DestinationCode  string
	DepartureDate    string // YYYY-MM-DD; empty disables the date filter
	MaxTransits      int    // <0 disables
	MinPrice         int64  // 0 disables
	MaxPrice         int64  // 0 disables
	Sort             string // "price_asc" | "price_desc" | "duration_asc" | "duration_desc" | "transits_asc" | "depart_asc"
	Page             int
	PageSize         int
}

// ---------------------------------------------------------------------------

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

// ---------------------------------------------------------------------------

func (r *airlineRepository) List(ctx context.Context) ([]domain.Airline, error) {
	var out []domain.Airline
	err := r.db.WithContext(ctx).Order("code ASC").Find(&out).Error
	return out, err
}

func (r *airlineRepository) Insert(ctx context.Context, a *domain.Airline) (*domain.Airline, error) {
	if err := r.db.WithContext(ctx).Create(a).Error; err != nil {
		return nil, err
	}
	return a, nil
}

func (r *airportRepository) List(ctx context.Context) ([]domain.Airport, error) {
	var out []domain.Airport
	err := r.db.WithContext(ctx).Order("code ASC").Find(&out).Error
	return out, err
}

func (r *flightRepository) FindByID(ctx context.Context, id string) (*domain.Flight, error) {
	var f domain.Flight
	err := r.db.WithContext(ctx).Preload("Airline").Preload("Origin").Preload("Dest").
		Where("id = ?", id).First(&f).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &f, nil
}

func (r *flightRepository) Search(ctx context.Context, q SearchQuery) ([]domain.Flight, int64, error) {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 || q.PageSize > 200 {
		q.PageSize = 20
	}

	tx := r.db.WithContext(ctx).Model(&domain.Flight{}).
		Joins("JOIN airports origin ON origin.id = flights.origin_airport_id").
		Joins("JOIN airports dest ON dest.id = flights.dest_airport_id")

	if q.OriginCode != "" {
		tx = tx.Where("origin.code = ?", q.OriginCode)
	}
	if q.DestinationCode != "" {
		tx = tx.Where("dest.code = ?", q.DestinationCode)
	}
	if q.DepartureDate != "" {
		// Day-bucket comparison; we keep the index hot by using a half-open range
		// instead of a function on the indexed column.
		if d, err := time.Parse("2006-01-02", q.DepartureDate); err == nil {
			start := d.UTC()
			end := start.Add(24 * time.Hour)
			tx = tx.Where("flights.departure_at >= ? AND flights.departure_at < ?", start, end)
		}
	}
	if q.MaxTransits >= 0 {
		tx = tx.Where("flights.transit_count <= ?", q.MaxTransits)
	}
	if q.MinPrice > 0 {
		tx = tx.Where("flights.base_price >= ?", q.MinPrice)
	}
	if q.MaxPrice > 0 {
		tx = tx.Where("flights.base_price <= ?", q.MaxPrice)
	}

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	switch q.Sort {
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
		Offset((q.Page - 1) * q.PageSize).Limit(q.PageSize).
		Select("flights.*").
		Find(&rows).Error
	return rows, total, err
}

func (r *flightRepository) AvailableSeats(ctx context.Context, flightID string) (int, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&domain.Seat{}).Where("flight_id = ? AND is_taken = false", flightID).Count(&n).Error
	return int(n), err
}

func (r *seatRepository) ListByFlight(ctx context.Context, flightID string) ([]domain.Seat, error) {
	var out []domain.Seat
	err := r.db.WithContext(ctx).Where("flight_id = ?", flightID).Order("\"row\" ASC, col ASC").Find(&out).Error
	return out, err
}

func (r *luggageRepository) ListByFlight(ctx context.Context, flightID string) ([]domain.LuggageAddon, error) {
	var out []domain.LuggageAddon
	err := r.db.WithContext(ctx).Where("flight_id = ?", flightID).Order("weight_kg ASC").Find(&out).Error
	return out, err
}

func (r *popularRepository) Top(ctx context.Context, limit int) ([]domain.PopularDestination, error) {
	if limit <= 0 {
		limit = 5
	}
	var out []domain.PopularDestination
	err := r.db.WithContext(ctx).Preload("Airport").Order("rank ASC").Limit(limit).Find(&out).Error
	return out, err
}
