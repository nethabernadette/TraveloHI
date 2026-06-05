package service

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"time"

	"github.com/travelohi/services/hotel/internal/cache"
	"github.com/travelohi/services/hotel/internal/domain"
	"github.com/travelohi/services/hotel/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	popularCacheKey  = "hotel:popular:"
	facilityCacheKey = "hotel:facilities:list"
	staticTTL        = 10 * time.Minute

	// Per-image upload guardrails for admin hotel photos. Mirrors the
	// allowlist + size cap the user-service enforces on avatars. Defense in
	// depth: the admin UI also checks these, but the server is the authority.
	maxHotelImageBytes = 5 * 1024 * 1024 // 5 MB per image
)

// allowedImageTypes is the MIME allowlist shared by hotel (and conceptually
// matching airline/profile) uploads.
var allowedImageTypes = map[string]bool{
	"image/png":  true,
	"image/jpeg": true,
	"image/webp": true,
}

// HotelView packs a Hotel domain row with its computed extras (images, facilities,
// rating averages, review count). Used by GetHotel + Search + GetPopularHotels.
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
	Search(ctx context.Context, q repository.SearchQuery) ([]HotelView, int64, error)
	GetHotel(ctx context.Context, id string) (*HotelView, error)
	GetRooms(ctx context.Context, hotelID string) ([]domain.RoomType, error)
	GetReviews(ctx context.Context, hotelID string, page, pageSize int) ([]domain.Review, int64, error)
	GetAvailability(ctx context.Context, hotelID, from, to string) ([]domain.Availability, error)
	GetPopularHotels(ctx context.Context, limit int) ([]HotelView, error)
	ListFacilities(ctx context.Context) ([]domain.Facility, error)
	SubmitReview(ctx context.Context, userID string, in SubmitReviewInput) (*domain.Review, error)
	InsertHotel(ctx context.Context, in InsertHotelInput) (*HotelView, error)
}

type InsertHotelInput struct {
	Name        string
	City        string
	Country     string
	Description string
	StarRating  int
	// Images is the legacy URL list — kept so seed code & older clients still
	// work. Each entry becomes one hotel_images row with only URL populated.
	Images []string
	// ImageBlobs is the admin-upload path. Each blob arrives with its own
	// content type and ends up as one hotel_images row with bytea + ContentType
	// populated and URL left empty.
	ImageBlobs  []InsertImageBlob
	FacilityIDs []string
}

type InsertImageBlob struct {
	Data        []byte
	ContentType string
}

type SubmitReviewInput struct {
	HotelID           string
	OrderItemID       string // booking item this review is tied to (already verified by the handler)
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

type Deps struct {
	Hotels   repository.HotelRepository
	Rooms    repository.RoomRepository
	Reviews  repository.ReviewRepository
	Avail    repository.AvailabilityRepository
	Facility repository.FacilityRepository
	Cache    *cache.Cache
	Logger   *slog.Logger
}

func NewHotelService(d Deps) HotelService {
	return &hotelService{
		hotels: d.Hotels, rooms: d.Rooms, reviews: d.Reviews,
		avail: d.Avail, facility: d.Facility,
		cache: d.Cache, logger: d.Logger,
	}
}

func (s *hotelService) Search(ctx context.Context, q repository.SearchQuery) ([]HotelView, int64, error) {
	hotels, total, err := s.hotels.Search(ctx, q)
	if err != nil {
		return nil, 0, status.Error(codes.Internal, err.Error())
	}
	views, err := s.fanOut(ctx, hotels)
	return views, total, err
}

func (s *hotelService) GetHotel(ctx context.Context, id string) (*HotelView, error) {
	h, err := s.hotels.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "hotel not found")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	views, err := s.fanOut(ctx, []domain.Hotel{*h})
	if err != nil {
		return nil, err
	}
	return &views[0], nil
}

func (s *hotelService) GetRooms(ctx context.Context, hotelID string) ([]domain.RoomType, error) {
	return s.rooms.ListByHotel(ctx, hotelID)
}

func (s *hotelService) GetReviews(ctx context.Context, hotelID string, page, pageSize int) ([]domain.Review, int64, error) {
	return s.reviews.ListByHotel(ctx, hotelID, page, pageSize)
}

func (s *hotelService) GetAvailability(ctx context.Context, hotelID, from, to string) ([]domain.Availability, error) {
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
	return s.avail.Range(ctx, hotelID, fromT, toT)
}

func (s *hotelService) GetPopularHotels(ctx context.Context, limit int) ([]HotelView, error) {
	if limit <= 0 {
		limit = 5
	}
	key := popularCacheKey + strconv.Itoa(limit)
	if raw, ok, _ := s.cache.Get(key); ok {
		var ids []string
		if err := json.Unmarshal(raw, &ids); err == nil {
			hotels := make([]domain.Hotel, 0, len(ids))
			for _, id := range ids {
				if h, err := s.hotels.FindByID(ctx, id); err == nil {
					hotels = append(hotels, *h)
				}
			}
			if len(hotels) > 0 {
				return s.fanOut(ctx, hotels)
			}
		}
	}
	hotels, err := s.hotels.TopPopular(ctx, limit)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	ids := make([]string, len(hotels))
	for i, h := range hotels {
		ids[i] = h.ID
	}
	if raw, err := json.Marshal(ids); err == nil {
		_ = s.cache.Set(key, raw, staticTTL)
	}
	return s.fanOut(ctx, hotels)
}

func (s *hotelService) ListFacilities(ctx context.Context) ([]domain.Facility, error) {
	if raw, ok, _ := s.cache.Get(facilityCacheKey); ok {
		var out []domain.Facility
		if err := json.Unmarshal(raw, &out); err == nil {
			return out, nil
		}
	}
	out, err := s.facility.List(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if raw, err := json.Marshal(out); err == nil {
		_ = s.cache.Set(facilityCacheKey, raw, staticTTL)
	}
	return out, nil
}

func (s *hotelService) SubmitReview(ctx context.Context, userID string, in SubmitReviewInput) (*domain.Review, error) {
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
	if in.OrderItemID == "" {
		return nil, status.Error(codes.InvalidArgument, "order_item_id is required")
	}
	if _, err := s.hotels.FindByID(ctx, in.HotelID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "hotel not found")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	// One review per booked stay. Friendly pre-check; the unique index on
	// reviews.order_item_id is the hard backstop against races.
	if exists, err := s.reviews.ExistsByOrderItem(ctx, in.OrderItemID); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	} else if exists {
		return nil, status.Error(codes.AlreadyExists, "you have already reviewed this booking")
	}
	rev := &domain.Review{
		HotelID:           in.HotelID,
		UserID:            userID,
		OrderItemID:       in.OrderItemID,
		Anonymous:         in.Anonymous,
		RatingCleanliness: in.RatingCleanliness,
		RatingComfort:     in.RatingComfort,
		RatingLocation:    in.RatingLocation,
		RatingService:     in.RatingService,
		Comment:           in.Comment,
	}
	if err := s.reviews.Insert(ctx, rev); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	// Invalidate popular cache since review counts shifted.
	_ = s.cache.Delete(popularCacheKey + "5")
	return rev, nil
}

func (s *hotelService) InsertHotel(ctx context.Context, in InsertHotelInput) (*HotelView, error) {
	if in.Name == "" || in.City == "" || in.Country == "" {
		return nil, status.Error(codes.InvalidArgument, "name, city, country are required")
	}
	if in.StarRating < 1 || in.StarRating > 5 {
		return nil, status.Error(codes.InvalidArgument, "star_rating must be 1..5")
	}
	// Merge URL-only and bytea-bearing images into a single slice; the
	// repository persists each as one row in insertion order.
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
		// Validate type + size server-side. Reject the whole insert with a
		// clear message rather than silently dropping a bad image.
		if !allowedImageTypes[ct] {
			return nil, status.Errorf(codes.InvalidArgument, "unsupported image type %q — use PNG, JPEG, or WebP", ct)
		}
		if len(blob.Data) > maxHotelImageBytes {
			return nil, status.Errorf(codes.InvalidArgument, "image exceeds %d MB limit", maxHotelImageBytes/(1024*1024))
		}
		images = append(images, domain.HotelImage{Data: blob.Data, ContentType: ct})
	}
	h, err := s.hotels.Insert(ctx, &domain.Hotel{
		Name:        in.Name,
		City:        in.City,
		Country:     in.Country,
		Description: in.Description,
		StarRating:  in.StarRating,
	}, images, in.FacilityIDs)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	_ = s.cache.Delete(popularCacheKey + "5")
	views, err := s.fanOut(ctx, []domain.Hotel{*h})
	if err != nil {
		return nil, err
	}
	return &views[0], nil
}

// fanOut hydrates a slice of hotels with images, facilities, and stat averages
// in three batched queries instead of N+1 per-hotel calls.
func (s *hotelService) fanOut(ctx context.Context, hotels []domain.Hotel) ([]HotelView, error) {
	if len(hotels) == 0 {
		return nil, nil
	}
	ids := make([]string, len(hotels))
	for i, h := range hotels {
		ids[i] = h.ID
	}
	stats, err := s.hotels.StatsFor(ctx, ids)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := make([]HotelView, len(hotels))
	for i, h := range hotels {
		images, _ := s.hotels.ImagesFor(ctx, h.ID)
		facs, _ := s.hotels.FacilitiesFor(ctx, h.ID)
		view := HotelView{Hotel: h, Images: images, Facilities: facs}
		if st, ok := stats[h.ID]; ok {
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
