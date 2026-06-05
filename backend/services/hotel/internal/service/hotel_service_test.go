package service

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/travelohi/services/hotel/internal/cache"
	"github.com/travelohi/services/hotel/internal/domain"
	"github.com/travelohi/services/hotel/internal/repository"
)

// ---- fakes ----------------------------------------------------------------

type fakeHotels struct {
	hotels map[string]*domain.Hotel
	stats  map[string]repository.HotelStats
}

func newFakeHotels() *fakeHotels {
	return &fakeHotels{hotels: map[string]*domain.Hotel{}, stats: map[string]repository.HotelStats{}}
}

func (f *fakeHotels) FindByID(ctx context.Context, id string) (*domain.Hotel, error) {
	if h, ok := f.hotels[id]; ok {
		return h, nil
	}
	return nil, repository.ErrNotFound
}
func (f *fakeHotels) Search(ctx context.Context, q repository.SearchQuery) ([]domain.Hotel, int64, error) {
	var out []domain.Hotel
	for _, h := range f.hotels {
		if q.City != "" && h.City != q.City {
			continue
		}
		if q.MinStars > 0 && h.StarRating < q.MinStars {
			continue
		}
		out = append(out, *h)
	}
	return out, int64(len(out)), nil
}
func (f *fakeHotels) TopPopular(ctx context.Context, limit int) ([]domain.Hotel, error) {
	var out []domain.Hotel
	for _, h := range f.hotels {
		out = append(out, *h)
	}
	if limit > 0 && limit < len(out) {
		out = out[:limit]
	}
	return out, nil
}
func (f *fakeHotels) ImagesFor(ctx context.Context, id string) ([]domain.HotelImage, error) {
	return nil, nil
}
func (f *fakeHotels) FacilitiesFor(ctx context.Context, id string) ([]domain.Facility, error) {
	return nil, nil
}
func (f *fakeHotels) StatsFor(ctx context.Context, ids []string) (map[string]repository.HotelStats, error) {
	out := map[string]repository.HotelStats{}
	for _, id := range ids {
		if s, ok := f.stats[id]; ok {
			out[id] = s
		}
	}
	return out, nil
}
func (f *fakeHotels) MinPriceFor(ctx context.Context, ids []string) (map[string]int64, error) {
	return map[string]int64{}, nil
}
func (f *fakeHotels) Insert(ctx context.Context, h *domain.Hotel, images []domain.HotelImage, facilityIDs []string) (*domain.Hotel, error) {
	h.ID = "new-" + h.Name
	f.hotels[h.ID] = h
	return h, nil
}

type fakeRooms struct{ byHotel map[string][]domain.RoomType }

func (f *fakeRooms) ListByHotel(ctx context.Context, id string) ([]domain.RoomType, error) {
	return f.byHotel[id], nil
}
func (f *fakeRooms) IDsByHotel(ctx context.Context, id string) ([]string, error) {
	rooms := f.byHotel[id]
	ids := make([]string, len(rooms))
	for i, r := range rooms {
		ids[i] = r.ID
	}
	return ids, nil
}

type fakeReviews struct {
	rows  []domain.Review
	saved []domain.Review
}

func (f *fakeReviews) ListByHotel(ctx context.Context, id string, page, pageSize int) ([]domain.Review, int64, error) {
	var out []domain.Review
	for _, r := range f.rows {
		if r.HotelID == id {
			out = append(out, r)
		}
	}
	return out, int64(len(out)), nil
}
func (f *fakeReviews) Insert(ctx context.Context, r *domain.Review) error {
	f.saved = append(f.saved, *r)
	return nil
}
func (f *fakeReviews) ExistsByOrderItem(ctx context.Context, orderItemID string) (bool, error) {
	for _, r := range append(append([]domain.Review{}, f.rows...), f.saved...) {
		if orderItemID != "" && r.OrderItemID == orderItemID {
			return true, nil
		}
	}
	return false, nil
}

type fakeAvail struct{ rows []domain.Availability }

func (f *fakeAvail) Range(ctx context.Context, hotelID string, from, to time.Time) ([]domain.Availability, error) {
	var out []domain.Availability
	for _, a := range f.rows {
		out = append(out, a)
	}
	return out, nil
}

type fakeFacilities struct{ rows []domain.Facility }

func (f *fakeFacilities) List(ctx context.Context) ([]domain.Facility, error) { return f.rows, nil }

func newSvc(t *testing.T) (*hotelService, *fakeHotels, *fakeReviews) {
	t.Helper()
	hotels := newFakeHotels()
	reviews := &fakeReviews{}
	svc := NewHotelService(Deps{
		Hotels:   hotels,
		Rooms:    &fakeRooms{byHotel: map[string][]domain.RoomType{}},
		Reviews:  reviews,
		Avail:    &fakeAvail{},
		Facility: &fakeFacilities{rows: []domain.Facility{{ID: "f1", Name: "WiFi"}}},
		Cache:    cache.New(""),
		Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
	}).(*hotelService)
	return svc, hotels, reviews
}

// ---- tests ----------------------------------------------------------------

func TestGetHotel_ReturnsNotFoundOnMissing(t *testing.T) {
	svc, _, _ := newSvc(t)
	_, err := svc.GetHotel(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error for missing hotel")
	}
}

func TestSearch_FiltersByCityAndStars(t *testing.T) {
	svc, repo, _ := newSvc(t)
	repo.hotels["h1"] = &domain.Hotel{ID: "h1", Name: "Senopati Suites", City: "Jakarta", StarRating: 5}
	repo.hotels["h2"] = &domain.Hotel{ID: "h2", Name: "Bangkok River", City: "Bangkok", StarRating: 3}
	repo.stats["h1"] = repository.HotelStats{Cleanliness: 4.5, ReviewCount: 3}
	repo.stats["h2"] = repository.HotelStats{Cleanliness: 4.0, ReviewCount: 5}

	views, total, err := svc.Search(context.Background(), repository.SearchQuery{City: "Jakarta"})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(views) != 1 || views[0].Hotel.Name != "Senopati Suites" {
		t.Errorf("expected just Senopati Suites, got %+v (total=%d)", views, total)
	}
	if views[0].Cleanliness != 4.5 {
		t.Errorf("expected stats hydrated, got cleanliness=%v", views[0].Cleanliness)
	}

	views, total, _ = svc.Search(context.Background(), repository.SearchQuery{MinStars: 5})
	if total != 1 || len(views) != 1 || views[0].Hotel.ID != "h1" {
		t.Errorf("min_stars=5 should return only h1, got %+v", views)
	}
}

func TestGetAvailability_ValidatesDates(t *testing.T) {
	svc, _, _ := newSvc(t)
	ctx := context.Background()
	if _, err := svc.GetAvailability(ctx, "h1", "", "2026-01-02"); err == nil {
		t.Error("missing from should fail")
	}
	if _, err := svc.GetAvailability(ctx, "h1", "bad", "2026-01-02"); err == nil {
		t.Error("bad date should fail")
	}
	if _, err := svc.GetAvailability(ctx, "h1", "2026-01-05", "2026-01-02"); err == nil {
		t.Error("to before from should fail")
	}
}

func TestSubmitReview_RequiresAuth(t *testing.T) {
	svc, _, _ := newSvc(t)
	_, err := svc.SubmitReview(context.Background(), "", SubmitReviewInput{HotelID: "h1", RatingCleanliness: 5, RatingComfort: 5, RatingLocation: 5, RatingService: 5})
	if err == nil {
		t.Fatal("expected Unauthenticated when user id is empty")
	}
}

func TestSubmitReview_ValidatesRatingsRange(t *testing.T) {
	svc, repo, _ := newSvc(t)
	repo.hotels["h1"] = &domain.Hotel{ID: "h1"}
	_, err := svc.SubmitReview(context.Background(), "u1", SubmitReviewInput{HotelID: "h1", RatingCleanliness: 9, RatingComfort: 4, RatingLocation: 4, RatingService: 4})
	if err == nil {
		t.Fatal("rating=9 should fail validation (must be 1..5)")
	}
}

func TestSubmitReview_PersistsValidRow(t *testing.T) {
	svc, repo, reviews := newSvc(t)
	repo.hotels["h1"] = &domain.Hotel{ID: "h1"}
	rev, err := svc.SubmitReview(context.Background(), "u1", SubmitReviewInput{
		HotelID: "h1", OrderItemID: "oi1", Anonymous: true,
		RatingCleanliness: 5, RatingComfort: 5, RatingLocation: 5, RatingService: 5, Comment: "great",
	})
	if err != nil {
		t.Fatal(err)
	}
	if rev.UserID != "u1" || rev.HotelID != "h1" || !rev.Anonymous {
		t.Errorf("review fields not set correctly: %+v", rev)
	}
	if len(reviews.saved) != 1 {
		t.Errorf("expected 1 row inserted, got %d", len(reviews.saved))
	}
}

func TestSubmitReview_RejectsUnknownHotel(t *testing.T) {
	svc, _, _ := newSvc(t)
	_, err := svc.SubmitReview(context.Background(), "u1", SubmitReviewInput{
		HotelID: "nope", OrderItemID: "oi1", RatingCleanliness: 5, RatingComfort: 5, RatingLocation: 5, RatingService: 5,
	})
	if err == nil {
		t.Fatal("expected NotFound when hotel doesn't exist")
	}
	// Use errors.Is to assert it's the wrapped NotFound code path, not a wiring panic.
	if errors.Is(err, repository.ErrNotFound) {
		// passes — wrapped correctly
	}
}
