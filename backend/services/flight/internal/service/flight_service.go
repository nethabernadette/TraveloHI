package service

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/travelohi/backend/services/flight/internal/cache"
	"github.com/travelohi/backend/services/flight/internal/domain"
	"github.com/travelohi/backend/services/flight/internal/repository"
)

const (
	airlinesCacheKey = "flight:airlines"
	airportsCacheKey = "flight:airports"
	popularCacheKey  = "flight:popular:"
	staticCacheTTL   = 10 * time.Minute
)

type FlightService interface {
	Search(ctx context.Context, query repository.SearchQuery) ([]domain.Flight, []int, int64, error)
	GetFlight(ctx context.Context, id string) (*domain.Flight, int, error)
	GetSeatMap(ctx context.Context, flightID string) ([]domain.Seat, error)
	ListAirlines(ctx context.Context) ([]domain.Airline, error)
	ListAirports(ctx context.Context) ([]domain.Airport, error)
	GetLuggageOptions(ctx context.Context, flightID string) ([]domain.LuggageAddon, error)
	GetPopularDestinations(ctx context.Context, limit int) ([]domain.PopularDestination, error)
	InsertAirline(ctx context.Context, input InsertAirlineInput) (*domain.Airline, error)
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

type Dependencies struct {
	Flights  repository.FlightRepository
	Seats    repository.SeatRepository
	Luggage  repository.LuggageRepository
	Airlines repository.AirlineRepository
	Airports repository.AirportRepository
	Popular  repository.PopularRepository
	Cache    *cache.Cache
	Logger   *slog.Logger
}

func NewFlightService(deps Dependencies) FlightService {
	return &flightService{
		flights:  deps.Flights,
		seats:    deps.Seats,
		luggage:  deps.Luggage,
		airlines: deps.Airlines,
		airports: deps.Airports,
		popular:  deps.Popular,
		cache:    deps.Cache,
		logger:   deps.Logger,
	}
}

func (service *flightService) Search(ctx context.Context, query repository.SearchQuery) ([]domain.Flight, []int, int64, error) {
	flights, total, err := service.flights.Search(ctx, query)
	if err != nil {
		return nil, nil, 0, err
	}
	avail := make([]int, len(flights))
	for i, flight := range flights {
		n, err := service.flights.AvailableSeats(ctx, flight.ID)
		if err != nil {
			service.logger.Warn("available seats lookup failed", "flight_id", flight.ID, "err", err)
		}
		avail[i] = n
	}
	return flights, avail, total, nil
}

func (service *flightService) GetFlight(ctx context.Context, id string) (*domain.Flight, int, error) {
	f, err := service.flights.FindByID(ctx, id)
	if err != nil {
		return nil, 0, err
	}
	n, _ := service.flights.AvailableSeats(ctx, f.ID)
	return f, n, nil
}

func (service *flightService) GetSeatMap(ctx context.Context, flightID string) ([]domain.Seat, error) {
	return service.seats.ListByFlight(ctx, flightID)
}

func (service *flightService) ListAirlines(ctx context.Context) ([]domain.Airline, error) {
	if raw, ok, _ := service.cache.Get(airlinesCacheKey); ok {
		var out []domain.Airline
		if err := json.Unmarshal(raw, &out); err == nil {
			return out, nil
		}
	}
	out, err := service.airlines.List(ctx)
	if err != nil {
		return nil, err
	}
	if raw, err := json.Marshal(out); err == nil {
		_ = service.cache.Set(airlinesCacheKey, raw, staticCacheTTL)
	}
	return out, nil
}

type InsertAirlineInput struct {
	Code            string
	Name            string
	LogoURL         string
	LogoData        []byte
	LogoContentType string
}

func (service *flightService) InsertAirline(ctx context.Context, in InsertAirlineInput) (*domain.Airline, error) {
	ct := in.LogoContentType
	if len(in.LogoData) > 0 && ct == "" {
		ct = "image/png"
	}
	a, err := service.airlines.Insert(ctx, &domain.Airline{
		Code:            in.Code,
		Name:            in.Name,
		LogoURL:         in.LogoURL,
		LogoData:        in.LogoData,
		LogoContentType: ct,
	})
	if err != nil {
		return nil, err
	}
	_ = service.cache.Delete(airlinesCacheKey)
	return a, nil
}

func (service *flightService) ListAirports(ctx context.Context) ([]domain.Airport, error) {
	if raw, ok, _ := service.cache.Get(airportsCacheKey); ok {
		var out []domain.Airport
		if err := json.Unmarshal(raw, &out); err == nil {
			return out, nil
		}
	}
	out, err := service.airports.List(ctx)
	if err != nil {
		return nil, err
	}
	if raw, err := json.Marshal(out); err == nil {
		_ = service.cache.Set(airportsCacheKey, raw, staticCacheTTL)
	}
	return out, nil
}

func (service *flightService) GetLuggageOptions(ctx context.Context, flightID string) ([]domain.LuggageAddon, error) {
	return service.luggage.ListByFlight(ctx, flightID)
}

func (service *flightService) GetPopularDestinations(ctx context.Context, limit int) ([]domain.PopularDestination, error) {
	if limit <= 0 {
		limit = 5
	}
	key := popularCacheKey + intToStr(limit)
	if raw, ok, _ := service.cache.Get(key); ok {
		var out []domain.PopularDestination
		if err := json.Unmarshal(raw, &out); err == nil {
			return out, nil
		}
	}
	out, err := service.popular.Top(ctx, limit)
	if err != nil {
		return nil, err
	}
	if raw, err := json.Marshal(out); err == nil {
		_ = service.cache.Set(key, raw, staticCacheTTL)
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
