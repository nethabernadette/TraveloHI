package service

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"time"

	"github.com/travelohi/backend/services/hotel/internal/cache"
	"github.com/travelohi/backend/services/hotel/internal/domain"
	"github.com/travelohi/backend/services/hotel/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	popularCacheKey  = "hotel:popular:"
	facilityCacheKey = "hotel:facilities:list"
	staticTTL        = 10 * time.Minute
)

type HotelView struct {
	Hotel       domain.Hotel
	Images      []domain.HotelImage
	Facilities  []domain.Facility
	Cleanliness float64
	Comfort     float64
	Location    float64
	Service     float64
	ReviewCount int
}

type HotelService interface {
	Search(ctx context.Context, query repository.SearchQuery) ([]HotelView, int64, error)
	GetHotel(ctx context.Context, id string) (*HotelView, error)
	GetRooms(ctx context.Context, hotelID string) ([]domain.RoomType, error)
	GetReviews(ctx context.Context, hotelID string, page, pageSize int) ([]domain.Review, int64, error)
	GetAvailability(ctx context.Context, hotelID, from, to string) ([]domain.Availability, error)
	GetPopularHotels(ctx context.Context, limit int) ([]HotelView, error)
	ListFacilities(ctx context.Context) ([]domain.Facility, error)
	SubmitReview(ctx context.Context, userID string, input SubmitReviewInput) (*domain.Review, error)
	InsertHotel(ctx context.Context, input InsertHotelInput) (*HotelView, error)
}

type InsertHotelInput struct {
	Name        string
	City        string
	Country     string
	Description string
	StarRating  int
	Images []string
	ImageBlobs  []InsertImageBlob
	FacilityIDs []string
}

type InsertImageBlob struct {
	Data        []byte
	ContentType string
}

type SubmitReviewInput struct {
	HotelID           string
	Anonymous         bool
	RatingCleanliness int
	RatingComfort     int
	RatingLocation    int
	RatingService     int
	Comment           string
}

type hotelService struct {
	hotels   repository.HotelRepository
	rooms    repository.RoomRepository
	reviews  repository.ReviewRepository
	avail    repository.AvailabilityRepository
	facility repository.FacilityRepository
	cache    *cache.Cache
	logger   *slog.Logger
}

type Dependencies struct {
	Hotels   repository.HotelRepository
	Rooms    repository.RoomRepository
	Reviews  repository.ReviewRepository
	Avail    repository.AvailabilityRepository
	Facility repository.FacilityRepository
	Cache    *cache.Cache
	Logger   *slog.Logger
}

func NewHotelService(deps Dependencies) HotelService {
	return &hotelService{
		hotels: deps.Hotels, rooms: deps.Rooms, reviews: deps.Reviews,
		avail: deps.Avail, facility: deps.Facility,
		cache: deps.Cache, logger: deps.Logger,
	}
}

func (service *hotelService) Search(ctx context.Context, query repository.SearchQuery) ([]HotelView, int64, error) {
	hotels, total, err := service.hotels.Search(ctx, query)
	if err != nil {
		return nil, 0, status.Error(codes.Internal, err.Error())
	}
	views, err := service.fanOut(ctx, hotels)
	return views, total, err
}

func (service *hotelService) GetHotel(ctx context.Context, id string) (*HotelView, error) {
	h, err := service.hotels.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "hotel not found")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	views, err := service.fanOut(ctx, []domain.Hotel{*h})
	if err != nil {
		return nil, err
	}
	return &views[0], nil
}

func (service *hotelService) GetRooms(ctx context.Context, hotelID string) ([]domain.RoomType, error) {
	return service.rooms.ListByHotel(ctx, hotelID)
}

func (service *hotelService) GetReviews(ctx context.Context, hotelID string, page, pageSize int) ([]domain.Review, int64, error) {
	return service.reviews.ListByHotel(ctx, hotelID, page, pageSize)
}

func (service *hotelService) GetAvailability(ctx context.Context, hotelID, from, to string) ([]domain.Availability, error) {
	if hotelID == "" || from == "" || to == "" {
		return nil, status.Error(codes.InvalidArgument, "hotel_id, from, to are required")
	}
	fromT, err := time.Parse("2006-01-02", from)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid from: %v", err)
	}
	toT, err := time.Parse("2006-01-02", to)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid to: %v", err)
	}
	if toT.Before(fromT) {
		return nil, status.Error(codes.InvalidArgument, "to must be >= from")
	}
	return service.avail.Range(ctx, hotelID, fromT, toT)
}

func (service *hotelService) GetPopularHotels(ctx context.Context, limit int) ([]HotelView, error) {
	if limit <= 0 {
		limit = 5
	}
	key := popularCacheKey + strconv.Itoa(limit)
	if raw, ok, _ := service.cache.Get(key); ok {
		var ids []string
		if err := json.Unmarshal(raw, &ids); err == nil {
			hotels := make([]domain.Hotel, 0, len(ids))
			for _, id := range ids {
				if h, err := service.hotels.FindByID(ctx, id); err == nil {
					hotels = append(hotels, *h)
				}
			}
			if len(hotels) > 0 {
				return service.fanOut(ctx, hotels)
			}
		}
	}
	hotels, err := service.hotels.TopPopular(ctx, limit)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	ids := make([]string, len(hotels))
	for i, h := range hotels {
		ids[i] = h.ID
	}
	if raw, err := json.Marshal(ids); err == nil {
		_ = service.cache.Set(key, raw, staticTTL)
	}
	return service.fanOut(ctx, hotels)
}

func (service *hotelService) ListFacilities(ctx context.Context) ([]domain.Facility, error) {
	if raw, ok, _ := service.cache.Get(facilityCacheKey); ok {
		var out []domain.Facility
		if err := json.Unmarshal(raw, &out); err == nil {
			return out, nil
		}
	}
	out, err := service.facility.List(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if raw, err := json.Marshal(out); err == nil {
		_ = service.cache.Set(facilityCacheKey, raw, staticTTL)
	}
	return out, nil
}

func (service *hotelService) SubmitReview(ctx context.Context, userID string, in SubmitReviewInput) (*domain.Review, error) {
	if userID == "" {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	if in.HotelID == "" {
		return nil, status.Error(codes.InvalidArgument, "hotel_id is required")
	}
	for _, r := range []int{in.RatingCleanliness, in.RatingComfort, in.RatingLocation, in.RatingService} {
		if r < 1 || r > 5 {
			return nil, status.Error(codes.InvalidArgument, "ratings must be between 1 and 5")
		}
	}
	if _, err := service.hotels.FindByID(ctx, in.HotelID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "hotel not found")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	rev := &domain.Review{
		HotelID:           in.HotelID,
		UserID:            userID,
		Anonymous:         in.Anonymous,
		RatingCleanliness: in.RatingCleanliness,
		RatingComfort:     in.RatingComfort,
		RatingLocation:    in.RatingLocation,
		RatingService:     in.RatingService,
		Comment:           in.Comment,
	}
	if err := service.reviews.Insert(ctx, rev); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	
	_ = service.cache.Delete(popularCacheKey + "5")
	return rev, nil
}

func (service *hotelService) InsertHotel(ctx context.Context, in InsertHotelInput) (*HotelView, error) {
	if in.Name == "" || in.City == "" || in.Country == "" {
		return nil, status.Error(codes.InvalidArgument, "name, city, country are required")
	}
	if in.StarRating < 1 || in.StarRating > 5 {
		return nil, status.Error(codes.InvalidArgument, "star_rating must be 1..5")
	}
	images := make([]domain.HotelImage, 0, len(in.Images)+len(in.ImageBlobs))
	for _, url := range in.Images {
		if url == "" {
			continue
		}
		images = append(images, domain.HotelImage{URL: url})
	}
	for _, blob := range in.ImageBlobs {
		if len(blob.Data) == 0 {
			continue
		}
		ct := blob.ContentType
		if ct == "" {
			ct = "image/jpeg"
		}
		images = append(images, domain.HotelImage{Data: blob.Data, ContentType: ct})
	}
	h, err := service.hotels.Insert(ctx, &domain.Hotel{
		Name:        in.Name,
		City:        in.City,
		Country:     in.Country,
		Description: in.Description,
		StarRating:  in.StarRating,
	}, images, in.FacilityIDs)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	_ = service.cache.Delete(popularCacheKey + "5")
	views, err := service.fanOut(ctx, []domain.Hotel{*h})
	if err != nil {
		return nil, err
	}
	return &views[0], nil
}

func (service *hotelService) fanOut(ctx context.Context, hotels []domain.Hotel) ([]HotelView, error) {
	if len(hotels) == 0 {
		return nil, nil
	}
	ids := make([]string, len(hotels))
	for i, hotel := range hotels {
		ids[i] = hotel.ID
	}
	stats, err := service.hotels.StatsFor(ctx, ids)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := make([]HotelView, len(hotels))
	for i, hotel := range hotels {
		images, _ := service.hotels.ImagesFor(ctx, hotel.ID)
		facs, _ := service.hotels.FacilitiesFor(ctx, hotel.ID)
		view := HotelView{Hotel: hotel, Images: images, Facilities: facs}
		if st, ok := stats[hotel.ID]; ok {
			view.Cleanliness = st.Cleanliness
			view.Comfort = st.Comfort
			view.Location = st.Location
			view.Service = st.Service
			view.ReviewCount = st.ReviewCount
		}
		out[i] = view
	}
	return out, nil
}
