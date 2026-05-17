package service

import (
	"context"
	"encoding/json"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/travelohi/backend/services/search/internal/cache"
	"github.com/travelohi/backend/services/search/internal/domain"
	flightpb "github.com/travelohi/backend/services/search/internal/pb/flight"
	hotelpb "github.com/travelohi/backend/services/search/internal/pb/hotel"
	"github.com/travelohi/backend/services/search/internal/repository"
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
	Search(ctx context.Context, input SearchInput) (*SearchResult, error)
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

type Dependencies struct {
	Repo      repository.SearchRepository
	Cache     *cache.Cache
	FlightCli flightpb.FlightServiceClient
	HotelCli  hotelpb.HotelServiceClient
	Logger    *slog.Logger
}

func NewSearchService(deps Dependencies) SearchService {
	return &searchService{
		repo: deps.Repo, cache: deps.Cache,
		flightCli: deps.FlightCli, hotelCli: deps.HotelCli,
		logger: deps.Logger,
	}
}

func (service *searchService) Search(ctx context.Context, input SearchInput) (*SearchResult, error) {
	if input.PageSize <= 0 {
		input.PageSize = 5
	}
	q := strings.TrimSpace(input.Query)
	if q == "" {
		return &SearchResult{}, nil
	}

	out := &SearchResult{}
	g, gctx := errgroup.WithContext(ctx)

	wantFlights := input.Kind == KindAll || input.Kind == KindFlight || input.Kind == ""
	wantHotels := input.Kind == KindAll || input.Kind == KindHotel || input.Kind == ""

	if wantFlights && service.flightCli != nil {
		g.Go(func() error {
			origin, err := service.flightCli.Search(gctx, &flightpb.SearchRequest{
				OriginCode: strings.ToUpper(q),
				PageSize:   int32(input.PageSize),
				Sort:       flightpb.FlightSort_PRICE_ASC,
			})
			if err == nil && origin.GetTotal() > 0 {
				out.Flights = origin.GetFlights()
				out.FlightTotal = int(origin.GetTotal())
				return nil
			}
			dest, err := service.flightCli.Search(gctx, &flightpb.SearchRequest{
				DestinationCode: strings.ToUpper(q),
				PageSize:        int32(input.PageSize),
				Sort:            flightpb.FlightSort_PRICE_ASC,
			})
			if err != nil {
				service.logger.Warn("flight search fan-out failed", "err", err)
				return nil
			}
			out.Flights = dest.GetFlights()
			out.FlightTotal = int(dest.GetTotal())
			return nil
		})
	}

	if wantHotels && service.hotelCli != nil {
		g.Go(func() error {
			res, err := service.hotelCli.Search(gctx, &hotelpb.SearchRequest{
				City:     q,
				PageSize: int32(input.PageSize),
				Sort:     hotelpb.HotelSort_RATING_DESC,
			})
			if err != nil {
				service.logger.Warn("hotel search fan-out failed", "err", err)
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

func (service *searchService) RecordSearch(ctx context.Context, userID, query string, kind SearchKind) error {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil
	}
	if kind == "" {
		kind = KindAll
	}
	return service.repo.Insert(ctx, &domain.SearchEvent{
		UserID: userID,
		Query:  q,
		Kind:   string(kind),
	})
}

func (service *searchService) Popular(ctx context.Context, limit int) ([]repository.PopularTerm, error) {
	if limit <= 0 {
		limit = 5
	}
	key := popularCacheKey + strconv.Itoa(limit)
	if raw, ok, _ := service.cache.Get(key); ok {
		var out []repository.PopularTerm
		if err := json.Unmarshal(raw, &out); err == nil {
			return out, nil
		}
	}
	out, err := service.repo.Popular(ctx, limit)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if raw, err := json.Marshal(out); err == nil {
		_ = service.cache.Set(key, raw, popularTTL)
	}
	return out, nil
}

func (service *searchService) UserHistory(ctx context.Context, userID string, limit int) ([]domain.SearchEvent, error) {
	if userID == "" {
		return nil, status.Error(codes.Unauthenticated, "user_id required")
	}
	return service.repo.UserHistory(ctx, userID, limit)
}
