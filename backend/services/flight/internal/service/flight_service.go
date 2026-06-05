package service

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/travelohi/services/flight/internal/cache"
	"github.com/travelohi/services/flight/internal/domain"
	"github.com/travelohi/services/flight/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	airlinesCacheKey = "flight:airlines"
	airportsCacheKey = "flight:airports"
	popularCacheKey  = "flight:popular:"
	staticCacheTTL   = 10 * time.Minute
)

type FlightService interface {
	Search(ctx context.Context, q repository.SearchQuery) ([]domain.Flight, []int, int64, error)
	GetFlight(ctx context.Context, id string) (*domain.Flight, int, error)
	GetSeatMap(ctx context.Context, flightID string) ([]domain.Seat, error)
	ListAirlines(ctx context.Context) ([]domain.Airline, error)
	ListAirports(ctx context.Context) ([]domain.Airport, error)
	GetLuggageOptions(ctx context.Context, flightID string) ([]domain.LuggageAddon, error)
	GetPopularDestinations(ctx context.Context, limit int) ([]domain.PopularDestination, error)
	InsertAirline(ctx context.Context, in InsertAirlineInput) (*domain.Airline, error)
}

type flightService struct {
	flights  repository.FlightRepository
	seats    repository.SeatRepository
	luggage  repository.LuggageRepository
	airlines repository.AirlineRepository
	airports repository.AirportRepository
	popular  repository.PopularRepository
	cache    *cache.Cache
	logger   *slog.Logger
}

type Deps struct {
	Flights  repository.FlightRepository
	Seats    repository.SeatRepository
	Luggage  repository.LuggageRepository
	Airlines repository.AirlineRepository
	Airports repository.AirportRepository
	Popular  repository.PopularRepository
	Cache    *cache.Cache
	Logger   *slog.Logger
}

func NewFlightService(d Deps) FlightService {
	return &flightService{
		flights:  d.Flights,
		seats:    d.Seats,
		luggage:  d.Luggage,
		airlines: d.Airlines,
		airports: d.Airports,
		popular:  d.Popular,
		cache:    d.Cache,
		logger:   d.Logger,
	}
}

// Search returns flights along with a parallel slice of available-seat counts
// so the handler can stamp each result with current availability without an
// extra round-trip per flight.
func (s *flightService) Search(ctx context.Context, q repository.SearchQuery) ([]domain.Flight, []int, int64, error) {
	flights, total, err := s.flights.Search(ctx, q)
	if err != nil {
		return nil, nil, 0, err
	}
	avail := make([]int, len(flights))
	for i, f := range flights {
		n, err := s.flights.AvailableSeats(ctx, f.ID)
		if err != nil {
			s.logger.Warn("available seats lookup failed", "flight_id", f.ID, "err", err)
		}
		avail[i] = n
	}
	return flights, avail, total, nil
}

func (s *flightService) GetFlight(ctx context.Context, id string) (*domain.Flight, int, error) {
	f, err := s.flights.FindByID(ctx, id)
	if err != nil {
		return nil, 0, err
	}
	n, _ := s.flights.AvailableSeats(ctx, f.ID)
	return f, n, nil
}

func (s *flightService) GetSeatMap(ctx context.Context, flightID string) ([]domain.Seat, error) {
	return s.seats.ListByFlight(ctx, flightID)
}

func (s *flightService) ListAirlines(ctx context.Context) ([]domain.Airline, error) {
	if raw, ok, _ := s.cache.Get(airlinesCacheKey); ok {
		var out []domain.Airline
		if err := json.Unmarshal(raw, &out); err == nil {
			return out, nil
		}
	}
	out, err := s.airlines.List(ctx)
	if err != nil {
		return nil, err
	}
	if raw, err := json.Marshal(out); err == nil {
		_ = s.cache.Set(airlinesCacheKey, raw, staticCacheTTL)
	}
	return out, nil
}

// InsertAirlineInput is the admin-upload payload. LogoURL is the legacy field
// (seed code still passes it). LogoData + LogoContentType, when present,
// store the file bytes inline as bytea; the read path rebuilds them into a
// `data:` URL so the public Airline.logo_url just works.
type InsertAirlineInput struct {
	Code            string
	Name            string
	LogoURL         string
	LogoData        []byte
	LogoContentType string
}

// Airline logo upload guardrails. Smaller cap than hotel photos — a logo is
// a small graphic, not a gallery shot.
const maxAirlineLogoBytes = 2 * 1024 * 1024 // 2 MB

var allowedLogoTypes = map[string]bool{
	"image/png":  true,
	"image/jpeg": true,
	"image/webp": true,
}

func (s *flightService) InsertAirline(ctx context.Context, in InsertAirlineInput) (*domain.Airline, error) {
	ct := in.LogoContentType
	if len(in.LogoData) > 0 {
		if ct == "" {
			ct = "image/png"
		}
		// Validate type + size server-side (the admin UI checks too).
		if !allowedLogoTypes[ct] {
			return nil, status.Errorf(codes.InvalidArgument, "unsupported logo type %q — use PNG, JPEG, or WebP", ct)
		}
		if len(in.LogoData) > maxAirlineLogoBytes {
			return nil, status.Errorf(codes.InvalidArgument, "logo exceeds %d MB limit", maxAirlineLogoBytes/(1024*1024))
		}
	}
	a, err := s.airlines.Insert(ctx, &domain.Airline{
		Code:            in.Code,
		Name:            in.Name,
		LogoURL:         in.LogoURL,
		LogoData:        in.LogoData,
		LogoContentType: ct,
	})
	if err != nil {
		return nil, err
	}
	_ = s.cache.Delete(airlinesCacheKey)
	return a, nil
}

func (s *flightService) ListAirports(ctx context.Context) ([]domain.Airport, error) {
	if raw, ok, _ := s.cache.Get(airportsCacheKey); ok {
		var out []domain.Airport
		if err := json.Unmarshal(raw, &out); err == nil {
			return out, nil
		}
	}
	out, err := s.airports.List(ctx)
	if err != nil {
		return nil, err
	}
	if raw, err := json.Marshal(out); err == nil {
		_ = s.cache.Set(airportsCacheKey, raw, staticCacheTTL)
	}
	return out, nil
}

func (s *flightService) GetLuggageOptions(ctx context.Context, flightID string) ([]domain.LuggageAddon, error) {
	return s.luggage.ListByFlight(ctx, flightID)
}

func (s *flightService) GetPopularDestinations(ctx context.Context, limit int) ([]domain.PopularDestination, error) {
	if limit <= 0 {
		limit = 5
	}
	key := popularCacheKey + intToStr(limit)
	if raw, ok, _ := s.cache.Get(key); ok {
		var out []domain.PopularDestination
		if err := json.Unmarshal(raw, &out); err == nil {
			return out, nil
		}
	}
	out, err := s.popular.Top(ctx, limit)
	if err != nil {
		return nil, err
	}
	if raw, err := json.Marshal(out); err == nil {
		_ = s.cache.Set(key, raw, staticCacheTTL)
	}
	return out, nil
}

func intToStr(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [12]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
