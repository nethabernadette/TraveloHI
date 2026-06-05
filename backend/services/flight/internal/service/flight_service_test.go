package service

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/travelohi/services/flight/internal/cache"
	"github.com/travelohi/services/flight/internal/domain"
	"github.com/travelohi/services/flight/internal/repository"
)

// ---- fake repositories ----------------------------------------------------

type fakeFlights struct {
	flights map[string]*domain.Flight
	avail   map[string]int
	calls   int // tracks how many times Search ran (for cache assertions)
}

func newFakeFlights() *fakeFlights {
	return &fakeFlights{flights: map[string]*domain.Flight{}, avail: map[string]int{}}
}

func (f *fakeFlights) FindByID(ctx context.Context, id string) (*domain.Flight, error) {
	if fl, ok := f.flights[id]; ok {
		return fl, nil
	}
	return nil, repository.ErrNotFound
}

func (f *fakeFlights) Search(ctx context.Context, q repository.SearchQuery) ([]domain.Flight, int64, error) {
	f.calls++
	var out []domain.Flight
	for _, fl := range f.flights {
		// SearchQuery uses an IATA code; the fake stores the same string in
		// OriginAirportID for simplicity so the filter is testable without
		// wiring the airports join.
		if q.OriginCode != "" && fl.OriginAirportID != q.OriginCode {
			continue
		}
		out = append(out, *fl)
	}
	return out, int64(len(out)), nil
}

func (f *fakeFlights) AvailableSeats(ctx context.Context, id string) (int, error) {
	return f.avail[id], nil
}

type fakeSeats struct{ rows []domain.Seat }

func (f *fakeSeats) ListByFlight(ctx context.Context, id string) ([]domain.Seat, error) { return f.rows, nil }

type fakeLuggage struct{ rows []domain.LuggageAddon }

func (f *fakeLuggage) ListByFlight(ctx context.Context, id string) ([]domain.LuggageAddon, error) {
	return f.rows, nil
}

type fakeAirlines struct{ rows []domain.Airline }

func (f *fakeAirlines) List(ctx context.Context) ([]domain.Airline, error) { return f.rows, nil }
func (f *fakeAirlines) Insert(ctx context.Context, a *domain.Airline) (*domain.Airline, error) {
	a.ID = "new-" + a.Code
	f.rows = append(f.rows, *a)
	return a, nil
}

type fakeAirports struct{ rows []domain.Airport }

func (f *fakeAirports) List(ctx context.Context) ([]domain.Airport, error) { return f.rows, nil }

type fakePopular struct{ rows []domain.PopularDestination }

func (f *fakePopular) Top(ctx context.Context, limit int) ([]domain.PopularDestination, error) {
	if limit <= 0 || limit > len(f.rows) {
		return f.rows, nil
	}
	return f.rows[:limit], nil
}

func newSvc(t *testing.T) (*flightService, *fakeFlights) {
	t.Helper()
	flights := newFakeFlights()
	svc := NewFlightService(Deps{
		Flights:  flights,
		Seats:    &fakeSeats{},
		Luggage:  &fakeLuggage{},
		Airlines: &fakeAirlines{rows: []domain.Airline{{ID: "a1", Code: "GA", Name: "Garuda"}}},
		Airports: &fakeAirports{rows: []domain.Airport{{ID: "ap1", Code: "CGK", City: "Jakarta"}}},
		Popular:  &fakePopular{rows: []domain.PopularDestination{{Rank: 1}, {Rank: 2}, {Rank: 3}}},
		Cache:    cache.New(""), // nil cache (addr="" returns nil)
		Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
	}).(*flightService)
	return svc, flights
}

// ---- tests ----------------------------------------------------------------

func TestSearch_FilterByOrigin(t *testing.T) {
	svc, repo := newSvc(t)
	repo.flights["f1"] = &domain.Flight{ID: "f1", OriginAirportID: "CGK", DestAirportID: "DPS"}
	repo.flights["f2"] = &domain.Flight{ID: "f2", OriginAirportID: "SUB", DestAirportID: "CGK"}
	repo.avail["f1"] = 20
	repo.avail["f2"] = 30

	flights, avail, total, err := svc.Search(context.Background(), repository.SearchQuery{OriginCode: "CGK"})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(flights) != 1 {
		t.Errorf("expected 1 hit for CGK, got %d (total=%d)", len(flights), total)
	}
	if flights[0].ID != "f1" {
		t.Errorf("expected f1, got %q", flights[0].ID)
	}
	if avail[0] != 20 {
		t.Errorf("expected available_seats=20 stamped alongside the flight, got %d", avail[0])
	}
}

func TestGetFlight_NotFound(t *testing.T) {
	svc, _ := newSvc(t)
	if _, _, err := svc.GetFlight(context.Background(), "missing"); err == nil {
		t.Fatal("expected NotFound for missing flight")
	}
}

func TestGetFlight_StampsAvailableSeats(t *testing.T) {
	svc, repo := newSvc(t)
	repo.flights["f1"] = &domain.Flight{ID: "f1", OriginAirportID: "CGK"}
	repo.avail["f1"] = 7
	_, avail, err := svc.GetFlight(context.Background(), "f1")
	if err != nil {
		t.Fatal(err)
	}
	if avail != 7 {
		t.Errorf("avail = %d, want 7", avail)
	}
}

func TestListAirports_PassesThrough(t *testing.T) {
	svc, _ := newSvc(t)
	out, err := svc.ListAirports(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 || out[0].Code != "CGK" {
		t.Errorf("expected single CGK airport, got %+v", out)
	}
}

func TestPopularDestinations_RespectsLimit(t *testing.T) {
	svc, _ := newSvc(t)
	out, err := svc.GetPopularDestinations(context.Background(), 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 2 {
		t.Errorf("limit=2 should return 2 rows, got %d", len(out))
	}
}
