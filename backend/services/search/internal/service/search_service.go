package service

import (
	"context"
	"encoding/json"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/travelohi/services/search/internal/cache"
	"github.com/travelohi/services/search/internal/domain"
	flightpb "github.com/travelohi/services/search/internal/pb/flight"
	hotelpb "github.com/travelohi/services/search/internal/pb/hotel"
	"github.com/travelohi/services/search/internal/repository"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	popularCacheKey = "search:popular:"
	popularTTL      = 5 * time.Minute
)

type SearchKind string

const (
	KindAll    SearchKind = "ALL"
	KindFlight SearchKind = "FLIGHT"
	KindHotel  SearchKind = "HOTEL"
)

type SearchInput struct {
	Query    string
	Kind     SearchKind
	PageSize int
}

type SearchResult struct {
	Flights     []*flightpb.Flight
	FlightTotal int
	Hotels      []*hotelpb.Hotel
	HotelTotal  int
}

type SearchService interface {
	Search(ctx context.Context, in SearchInput) (*SearchResult, error)
	RecordSearch(ctx context.Context, userID, query string, kind SearchKind) error
	Popular(ctx context.Context, limit int) ([]repository.PopularTerm, error)
	UserHistory(ctx context.Context, userID string, limit int) ([]domain.SearchEvent, error)
}

type searchService struct {
	repo      repository.SearchRepository
	cache     *cache.Cache
	flightCli flightpb.FlightServiceClient
	hotelCli  hotelpb.HotelServiceClient
	logger    *slog.Logger
}

type Deps struct {
	Repo      repository.SearchRepository
	Cache     *cache.Cache
	FlightCli flightpb.FlightServiceClient
	HotelCli  hotelpb.HotelServiceClient
	Logger    *slog.Logger
}

func NewSearchService(d Deps) SearchService {
	return &searchService{
		repo: d.Repo, cache: d.Cache,
		flightCli: d.FlightCli, hotelCli: d.HotelCli,
		logger: d.Logger,
	}
}

// Search fans out to flight + hotel in parallel via errgroup. Either catalog
// being slow or unreachable degrades that half only; the other half still
// returns. Anonymous calls are fine; we never need userID here.
func (s *searchService) Search(ctx context.Context, in SearchInput) (*SearchResult, error) {
	if in.PageSize <= 0 {
		in.PageSize = 5
	}
	q := strings.TrimSpace(in.Query)
	if q == "" {
		return &SearchResult{}, nil
	}

	out := &SearchResult{}
	g, gctx := errgroup.WithContext(ctx)

	wantFlights := in.Kind == KindAll || in.Kind == KindFlight || in.Kind == ""
	wantHotels := in.Kind == KindAll || in.Kind == KindHotel || in.Kind == ""

	if wantFlights && s.flightCli != nil {
		g.Go(func() error {
			// Free-text matches against airport IATA code; we try origin first
			// and fall back to destination so a single-leg query "DPS" still
			// surfaces both "from Bali" and "to Bali" flights.
			origin, err := s.flightCli.Search(gctx, &flightpb.SearchRequest{
				OriginCode: strings.ToUpper(q),
				PageSize:   int32(in.PageSize),
				Sort:       flightpb.FlightSort_PRICE_ASC,
			})
			if err == nil && origin.GetTotal() > 0 {
				out.Flights = origin.GetFlights()
				out.FlightTotal = int(origin.GetTotal())
				return nil
			}
			dest, err := s.flightCli.Search(gctx, &flightpb.SearchRequest{
				DestinationCode: strings.ToUpper(q),
				PageSize:        int32(in.PageSize),
				Sort:            flightpb.FlightSort_PRICE_ASC,
			})
			if err != nil {
				s.logger.Warn("flight search fan-out failed", "err", err)
				return nil
			}
			out.Flights = dest.GetFlights()
			out.FlightTotal = int(dest.GetTotal())
			return nil
		})
	}

	if wantHotels && s.hotelCli != nil {
		g.Go(func() error {
			res, err := s.hotelCli.Search(gctx, &hotelpb.SearchRequest{
				City:     q,
				PageSize: int32(in.PageSize),
				Sort:     hotelpb.HotelSort_RATING_DESC,
			})
			if err != nil {
				s.logger.Warn("hotel search fan-out failed", "err", err)
				return nil
			}
			out.Hotels = res.GetHotels()
			out.HotelTotal = int(res.GetTotal())
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return out, nil
}

// RecordSearch is fire-and-forget — callers spawn a goroutine; we still propagate
// the user_id (empty when anonymous) so per-user history works.
func (s *searchService) RecordSearch(ctx context.Context, userID, query string, kind SearchKind) error {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil
	}
	if kind == "" {
		kind = KindAll
	}
	return s.repo.Insert(ctx, &domain.SearchEvent{
		UserID: userID,
		Query:  q,
		Kind:   string(kind),
	})
}

func (s *searchService) Popular(ctx context.Context, limit int) ([]repository.PopularTerm, error) {
	if limit <= 0 {
		limit = 5
	}
	key := popularCacheKey + strconv.Itoa(limit)
	if raw, ok, _ := s.cache.Get(key); ok {
		var out []repository.PopularTerm
		if err := json.Unmarshal(raw, &out); err == nil {
			return out, nil
		}
	}
	out, err := s.repo.Popular(ctx, limit)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if raw, err := json.Marshal(out); err == nil {
		_ = s.cache.Set(key, raw, popularTTL)
	}
	return out, nil
}

func (s *searchService) UserHistory(ctx context.Context, userID string, limit int) ([]domain.SearchEvent, error) {
	if userID == "" {
		return nil, status.Error(codes.Unauthenticated, "user_id required")
	}
	return s.repo.UserHistory(ctx, userID, limit)
}
