package repository

import (
	"context"
	"errors"
	"time"

	"github.com/travelohi/services/hotel/internal/domain"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("not found")

// HotelStats packs the four rating averages + count so we can populate the
// `Hotel` proto in a single query.
type HotelStats struct {
	HotelID      string
	Cleanliness  float64
	Comfort      float64
	Location     float64
	Service      float64
	ReviewCount  int
}

type SearchQuery struct {
	// City is an exact-match (case-insensitive) on hotels.city. Kept for
	// callers that already know the city name. Empty = no city filter.
	City string
	// Query is a free-text fuzzy match across name / city / country /
	// description. Used by the global navbar search so a "Gading Serpong"
	// or "Bali" query matches hotels by location/name without forcing a
	// specific city dropdown.
	Query string
	// FacilityIDs is an AND-match: the result hotel must have every listed
	// facility. Empty = no facility filter.
	FacilityIDs []string
	MinStars    int
	Sort        string // "rating_desc" | "price_asc" | "price_desc" | "rooms_desc" | "reviews_desc"
	Page        int
	PageSize    int
}

type HotelRepository interface {
	FindByID(ctx context.Context, id string) (*domain.Hotel, error)
	Search(ctx context.Context, q SearchQuery) ([]domain.Hotel, int64, error)
	TopPopular(ctx context.Context, limit int) ([]domain.Hotel, error)
	ImagesFor(ctx context.Context, hotelID string) ([]domain.HotelImage, error)
	FacilitiesFor(ctx context.Context, hotelID string) ([]domain.Facility, error)
	StatsFor(ctx context.Context, hotelIDs []string) (map[string]HotelStats, error)
	MinPriceFor(ctx context.Context, hotelIDs []string) (map[string]int64, error)
	Insert(ctx context.Context, h *domain.Hotel, images []domain.HotelImage, facilityIDs []string) (*domain.Hotel, error)
}

type RoomRepository interface {
	ListByHotel(ctx context.Context, hotelID string) ([]domain.RoomType, error)
	IDsByHotel(ctx context.Context, hotelID string) ([]string, error)
}

type ReviewRepository interface {
	ListByHotel(ctx context.Context, hotelID string, page, pageSize int) ([]domain.Review, int64, error)
	Insert(ctx context.Context, r *domain.Review) error
	// ExistsByOrderItem reports whether a review already exists for a booked
	// order item — enforces "one review per booking" (with the DB unique index
	// as the backstop).
	ExistsByOrderItem(ctx context.Context, orderItemID string) (bool, error)
}

type AvailabilityRepository interface {
	Range(ctx context.Context, hotelID string, from, to time.Time) ([]domain.Availability, error)
}

type FacilityRepository interface {
	List(ctx context.Context) ([]domain.Facility, error)
}

// ---------------------------------------------------------------------------

type hotelRepository struct{ db *gorm.DB }
type roomRepository struct{ db *gorm.DB }
type reviewRepository struct{ db *gorm.DB }
type availRepository struct{ db *gorm.DB }
type facilityRepository struct{ db *gorm.DB }

func NewHotelRepository(db *gorm.DB) HotelRepository             { return &hotelRepository{db: db} }
func NewRoomRepository(db *gorm.DB) RoomRepository               { return &roomRepository{db: db} }
func NewReviewRepository(db *gorm.DB) ReviewRepository           { return &reviewRepository{db: db} }
func NewAvailabilityRepository(db *gorm.DB) AvailabilityRepository {
	return &availRepository{db: db}
}
func NewFacilityRepository(db *gorm.DB) FacilityRepository { return &facilityRepository{db: db} }

// ---------------------------------------------------------------------------

func (r *hotelRepository) FindByID(ctx context.Context, id string) (*domain.Hotel, error) {
	var h domain.Hotel
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&h).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &h, nil
}

// Insert creates a hotel row plus its m2m facility links and any image rows.
// All three live in one transaction so a half-inserted hotel can't appear
// in Search results without its decoration.
//
// images is the caller's pre-built slice of HotelImage rows — either URL-only
// (legacy / seed) or bytea-bearing (admin upload). The repository doesn't
// distinguish; the read path in hotelViewToProto picks the right one when
// it builds the response.
func (r *hotelRepository) Insert(ctx context.Context, h *domain.Hotel, images []domain.HotelImage, facilityIDs []string) (*domain.Hotel, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(h).Error; err != nil {
			return err
		}
		for _, fid := range facilityIDs {
			if err := tx.Create(&domain.HotelFacility{HotelID: h.ID, FacilityID: fid}).Error; err != nil {
				return err
			}
		}
		for i := range images {
			images[i].HotelID = h.ID
			if images[i].Position == 0 {
				images[i].Position = i
			}
			if err := tx.Create(&images[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return h, nil
}

func (r *hotelRepository) Search(ctx context.Context, q SearchQuery) ([]domain.Hotel, int64, error) {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 || q.PageSize > 100 {
		q.PageSize = 20
	}

	tx := r.db.WithContext(ctx).Model(&domain.Hotel{})
	if q.City != "" {
		tx = tx.Where("LOWER(city) = LOWER(?)", q.City)
	}
	if q.Query != "" {
		// Fuzzy match across the columns users naturally type into the
		// global search. ILIKE is the case-insensitive variant in Postgres.
		needle := "%" + q.Query + "%"
		tx = tx.Where(
			"name ILIKE ? OR city ILIKE ? OR country ILIKE ? OR description ILIKE ?",
			needle, needle, needle, needle,
		)
	}
	if q.MinStars > 0 {
		tx = tx.Where("star_rating >= ?", q.MinStars)
	}
	// Facility filter: AND-match — every listed facility must be linked to
	// the hotel. An EXISTS subquery per ID keeps the index plan simple
	// and respects the (hotel_id, facility_id) unique key on hotel_facilities.
	for _, fid := range q.FacilityIDs {
		if fid == "" {
			continue
		}
		tx = tx.Where(
			"EXISTS (SELECT 1 FROM hotel_facilities WHERE hotel_facilities.hotel_id = hotels.id AND hotel_facilities.facility_id = ?)",
			fid,
		)
	}

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	switch q.Sort {
	case "rating_desc":
		tx = tx.Order("star_rating DESC, name ASC")
	case "price_asc", "price_desc":
		// Sort by min room price via a correlated subquery to avoid a second round-trip.
		// The COALESCE pushes price-less hotels to the back for ASC.
		dir := "ASC"
		if q.Sort == "price_desc" {
			dir = "DESC"
		}
		tx = tx.Order("(SELECT COALESCE(MIN(base_price), 9999999999) FROM room_types WHERE room_types.hotel_id = hotels.id) " + dir + ", name ASC")
	case "rooms_desc":
		// Total inventory across all room types per hotel. COALESCE handles
		// hotels with no room_types rows (would otherwise sort NULL last on
		// some Postgres configs); the secondary "name ASC" makes ties stable
		// so pagination doesn't shuffle on equal counts.
		tx = tx.Order("(SELECT COALESCE(SUM(total_rooms), 0) FROM room_types WHERE room_types.hotel_id = hotels.id) DESC, name ASC")
	case "reviews_desc":
		// review_count is NOT denormalised on hotels — it's computed via
		// COUNT(reviews) in StatsFor. Use a correlated subquery here so we
		// stay schema-stable and don't risk drift from a double-write column.
		// Postgres planner is happy with this on the seeded 5-hotel scale.
		tx = tx.Order("(SELECT COUNT(*) FROM reviews WHERE reviews.hotel_id = hotels.id) DESC, name ASC")
	default:
		tx = tx.Order("name ASC")
	}

	var rows []domain.Hotel
	err := tx.Offset((q.Page - 1) * q.PageSize).Limit(q.PageSize).Find(&rows).Error
	return rows, total, err
}

func (r *hotelRepository) TopPopular(ctx context.Context, limit int) ([]domain.Hotel, error) {
	if limit <= 0 {
		limit = 5
	}
	// "Popular" proxy = most reviews; ties broken by star rating.
	var rows []domain.Hotel
	err := r.db.WithContext(ctx).
		Table("hotels").
		Select("hotels.*, COUNT(reviews.id) AS review_count").
		Joins("LEFT JOIN reviews ON reviews.hotel_id = hotels.id").
		Group("hotels.id").
		Order("review_count DESC, hotels.star_rating DESC").
		Limit(limit).
		Find(&rows).Error
	return rows, err
}

func (r *hotelRepository) ImagesFor(ctx context.Context, hotelID string) ([]domain.HotelImage, error) {
	var out []domain.HotelImage
	err := r.db.WithContext(ctx).Where("hotel_id = ?", hotelID).Order("position ASC").Find(&out).Error
	return out, err
}

func (r *hotelRepository) FacilitiesFor(ctx context.Context, hotelID string) ([]domain.Facility, error) {
	var out []domain.Facility
	err := r.db.WithContext(ctx).
		Table("facilities").
		Joins("JOIN hotel_facilities ON hotel_facilities.facility_id = facilities.id").
		Where("hotel_facilities.hotel_id = ?", hotelID).
		Order("facilities.name ASC").
		Find(&out).Error
	return out, err
}

func (r *hotelRepository) StatsFor(ctx context.Context, hotelIDs []string) (map[string]HotelStats, error) {
	out := map[string]HotelStats{}
	if len(hotelIDs) == 0 {
		return out, nil
	}
	type row struct {
		HotelID     string
		Cleanliness float64
		Comfort     float64
		Location    float64
		Service     float64
		ReviewCount int
	}
	var rows []row
	err := r.db.WithContext(ctx).
		Table("reviews").
		Select("hotel_id, AVG(rating_cleanliness) AS cleanliness, AVG(rating_comfort) AS comfort, AVG(rating_location) AS location, AVG(rating_service) AS service, COUNT(*) AS review_count").
		Where("hotel_id IN ?", hotelIDs).
		Group("hotel_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.HotelID] = HotelStats{
			HotelID:     r.HotelID,
			Cleanliness: r.Cleanliness,
			Comfort:     r.Comfort,
			Location:    r.Location,
			Service:     r.Service,
			ReviewCount: r.ReviewCount,
		}
	}
	return out, nil
}

func (r *hotelRepository) MinPriceFor(ctx context.Context, hotelIDs []string) (map[string]int64, error) {
	out := map[string]int64{}
	if len(hotelIDs) == 0 {
		return out, nil
	}
	type row struct {
		HotelID string
		Min     int64
	}
	var rows []row
	err := r.db.WithContext(ctx).
		Table("room_types").
		Select("hotel_id, MIN(base_price) AS min").
		Where("hotel_id IN ?", hotelIDs).
		Group("hotel_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.HotelID] = r.Min
	}
	return out, nil
}

// ---------------------------------------------------------------------------

func (r *roomRepository) ListByHotel(ctx context.Context, hotelID string) ([]domain.RoomType, error) {
	var out []domain.RoomType
	err := r.db.WithContext(ctx).Where("hotel_id = ?", hotelID).Order("base_price ASC").Find(&out).Error
	return out, err
}

func (r *roomRepository) IDsByHotel(ctx context.Context, hotelID string) ([]string, error) {
	var out []string
	err := r.db.WithContext(ctx).Model(&domain.RoomType{}).Where("hotel_id = ?", hotelID).Pluck("id", &out).Error
	return out, err
}

// ---------------------------------------------------------------------------

func (r *reviewRepository) ListByHotel(ctx context.Context, hotelID string, page, pageSize int) ([]domain.Review, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	var total int64
	if err := r.db.WithContext(ctx).Model(&domain.Review{}).Where("hotel_id = ?", hotelID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []domain.Review
	err := r.db.WithContext(ctx).
		Where("hotel_id = ?", hotelID).
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&rows).Error
	return rows, total, err
}

func (r *reviewRepository) Insert(ctx context.Context, rev *domain.Review) error {
	return r.db.WithContext(ctx).Create(rev).Error
}

func (r *reviewRepository) ExistsByOrderItem(ctx context.Context, orderItemID string) (bool, error) {
	if orderItemID == "" {
		return false, nil
	}
	var count int64
	if err := r.db.WithContext(ctx).Model(&domain.Review{}).
		Where("order_item_id = ?", orderItemID).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// ---------------------------------------------------------------------------

func (r *availRepository) Range(ctx context.Context, hotelID string, from, to time.Time) ([]domain.Availability, error) {
	var out []domain.Availability
	err := r.db.WithContext(ctx).
		Table("availabilities").
		Joins("JOIN room_types ON room_types.id = availabilities.room_type_id").
		Where("room_types.hotel_id = ? AND availabilities.date BETWEEN ? AND ?", hotelID, from, to).
		Order("availabilities.room_type_id ASC, availabilities.date ASC").
		Find(&out).Error
	return out, err
}

func (r *facilityRepository) List(ctx context.Context) ([]domain.Facility, error) {
	var out []domain.Facility
	err := r.db.WithContext(ctx).Order("name ASC").Find(&out).Error
	return out, err
}
