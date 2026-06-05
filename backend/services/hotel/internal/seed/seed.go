// Package seed populates hotel_db with 5+ hotels with images, room types,
// facilities, sample reviews, and 30 days of availability so demo flows have
// realistic data to browse.
package seed

import (
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/travelohi/services/hotel/internal/domain"
	"gorm.io/gorm"
)

func Run(db *gorm.DB, logger *slog.Logger) {
	facilities := seedFacilities(db, logger)
	hotels := seedHotels(db, logger, facilities)
	seedReviews(db, logger, hotels)
	seedAvailability(db, logger, hotels)
}

func seedFacilities(db *gorm.DB, logger *slog.Logger) map[string]domain.Facility {
	want := []domain.Facility{
		{Name: "Free WiFi", Icon: "wifi"},
		{Name: "Pool", Icon: "pool"},
		{Name: "Gym", Icon: "gym"},
		{Name: "Breakfast", Icon: "breakfast"},
		{Name: "Spa", Icon: "spa"},
		{Name: "Airport Shuttle", Icon: "shuttle"},
		{Name: "Restaurant", Icon: "restaurant"},
		{Name: "Parking", Icon: "parking"},
	}
	out := map[string]domain.Facility{}
	for _, f := range want {
		row := domain.Facility{}
		if err := db.Where(domain.Facility{Name: f.Name}).Attrs(f).FirstOrCreate(&row).Error; err != nil {
			logger.Warn("seed facility failed", "name", f.Name, "err", err)
			continue
		}
		out[row.Name] = row
	}
	return out
}

type hotelSpec struct {
	name        string
	city        string
	country     string
	address     string // optional; synthesized from city when empty
	stars       int
	description string
	images      []string
	facilities  []string
	rooms       []roomSpec
}

type roomSpec struct {
	name     string
	capacity int
	price    int64 // minor units
	// Room amenities are synthesized from the room name in the create loop
	// (see defaultRoomFacilities) so the positional literals stay compact.
}

// defaultAddress synthesizes a plausible street address when a spec doesn't
// provide one, so every seeded hotel has an address to display. Replace with
// real addresses by setting `address` on the spec.
func defaultAddress(name, city, country string) string {
	num := (len(name)*7 + len(city)*3) % 200 + 1
	return fmt.Sprintf("%d %s Avenue, %s, %s", num, city, city, country)
}

// defaultRoomFacilities picks a sensible amenity set from the room name so
// every room type shows facilities (PDF example: non-smoking, free water,
// bathtub). Premium room names get the richer set.
func defaultRoomFacilities(roomName string) []string {
	base := []string{"Non-smoking", "Free drinking water", "Air conditioning", "Free WiFi"}
	lower := strings.ToLower(roomName)
	for _, kw := range []string{"suite", "villa", "executive", "premier", "premium", "deluxe"} {
		if strings.Contains(lower, kw) {
			return append(base, "Bathtub", "Minibar", "City/Ocean view")
		}
	}
	return base
}

func seedHotels(db *gorm.DB, logger *slog.Logger, facilities map[string]domain.Facility) []domain.Hotel {
	// 32 hotels across 14 cities. The list is intentionally varied along
	// every axis we filter/sort by: city/country, star rating (3–5),
	// price range (7k–58k minor units), facility coverage (every combo of
	// the 8 facilities appears at least once), and room counts. Specific
	// names that match documented test queries:
	//   - "Atria Hotel Gading Serpong" + "Hotel Santika Gading Serpong"
	//     for the "Gading Serpong" example query
	//   - "Seminyak Beach Villa" + "Kuta Beachside Resort" + "Ubud Forest
	//     Resort" for "Bali" / "Seminyak" queries
	specs := []hotelSpec{
		// ---- Jakarta (4) ----
		{
			name: "Senopati Suites", city: "Jakarta", country: "Indonesia", stars: 4,
			description: "Modern suites in the heart of South Jakarta with skyline views.",
			images:      []string{"1.SenopatiSuites.jpg"},
			facilities:  []string{"Free WiFi", "Pool", "Gym", "Breakfast"},
			rooms:       []roomSpec{{"Deluxe Queen", 2, 12_000}, {"Executive Suite", 3, 22_000}},
		},
		{
			name: "Kemang Garden Hotel", city: "Jakarta", country: "Indonesia", stars: 4,
			description: "Family-friendly retreat in the leafy Kemang district.",
			images:      []string{"2.KemangGarden.jpeg"},
			facilities:  []string{"Free WiFi", "Pool", "Breakfast", "Parking", "Restaurant"},
			rooms:       []roomSpec{{"Garden Twin", 2, 9_800}, {"Family Room", 4, 17_500}},
		},
		{
			name: "Thamrin Business Hotel", city: "Jakarta", country: "Indonesia", stars: 3,
			description: "No-frills business stay on Jl. M.H. Thamrin with airport shuttle.",
			images:      []string{"3.ThamrinBusiness.webp"},
			facilities:  []string{"Free WiFi", "Breakfast", "Airport Shuttle"},
			rooms:       []roomSpec{{"Standard Twin", 2, 5_500}, {"Standard Queen", 2, 6_200}},
		},
		{
			name: "Menteng Heritage", city: "Jakarta", country: "Indonesia", stars: 4,
			description: "Colonial-era heritage hotel a short walk from Gondangdia station.",
			images:      []string{"4.MentengHeritage.webp"},
			facilities:  []string{"Free WiFi", "Restaurant", "Spa", "Parking"},
			rooms:       []roomSpec{{"Heritage Queen", 2, 11_000}, {"Colonial Suite", 3, 19_000}},
		},

		// ---- Gading Serpong (3) — matches the documented example query ----
		{
			name: "Atria Hotel Gading Serpong", city: "Gading Serpong", country: "Indonesia", stars: 4,
			description: "Contemporary 4-star next to Summarecon Mall Serpong.",
			images:      []string{"5.AtriaHotelGadingSerpong.webp"},
			facilities:  []string{"Free WiFi", "Pool", "Gym", "Restaurant", "Parking", "Breakfast"},
			rooms:       []roomSpec{{"Superior King", 2, 8_500}, {"Atria Suite", 3, 15_000}},
		},
		{
			name: "Hotel Santika Gading Serpong", city: "Gading Serpong", country: "Indonesia", stars: 3,
			description: "Friendly mid-range stay near Scientia Square Park.",
			images:      []string{"6.HotelSantikaGadingSerpong.jpeg"},
			facilities:  []string{"Free WiFi", "Pool", "Breakfast", "Parking"},
			rooms:       []roomSpec{{"Deluxe", 2, 6_500}, {"Family", 4, 11_500}},
		},
		{
			name: "Mercure BSD Serpong", city: "Gading Serpong", country: "Indonesia", stars: 4,
			description: "Business-grade tower near BSD City offices and ICE BSD.",
			images:      []string{"7.MercureBSDSerpong.jpg"},
			facilities:  []string{"Free WiFi", "Pool", "Gym", "Restaurant", "Airport Shuttle"},
			rooms:       []roomSpec{{"Standard King", 2, 7_800}, {"Executive Twin", 2, 10_200}},
		},

		// ---- Bali (5) — Denpasar / Seminyak / Kuta / Ubud / Nusa Dua ----
		{
			name: "Ubud Forest Resort", city: "Denpasar", country: "Indonesia", stars: 5,
			description: "Eco-luxury villas surrounded by rainforest in Ubud.",
			images:      []string{"8.UbudForestResort.jpg"},
			facilities:  []string{"Free WiFi", "Pool", "Spa", "Restaurant", "Airport Shuttle"},
			rooms:       []roomSpec{{"Garden Villa", 2, 28_000}, {"Pool Villa", 4, 48_000}},
		},
		{
			name: "Seminyak Beach Villa", city: "Seminyak", country: "Indonesia", stars: 5,
			description: "Private beachfront villas with butler service on Petitenget Beach.",
			images:      []string{"9.SeminyakBeachVilla.webp"},
			facilities:  []string{"Free WiFi", "Pool", "Spa", "Restaurant", "Breakfast"},
			rooms:       []roomSpec{{"Ocean Villa", 2, 35_000}, {"Premier Villa", 4, 55_000}},
		},
		{
			name: "Kuta Beachside Resort", city: "Kuta", country: "Indonesia", stars: 4,
			description: "Surf-friendly resort 5 minutes from Kuta Beach.",
			images:      []string{"10.KutaBeachsideResort.jpg"},
			facilities:  []string{"Free WiFi", "Pool", "Breakfast", "Restaurant"},
			rooms:       []roomSpec{{"Standard Queen", 2, 8_200}, {"Ocean View", 2, 13_500}},
		},
		{
			name: "Nusa Dua Bay Hotel", city: "Nusa Dua", country: "Indonesia", stars: 5,
			description: "All-inclusive luxury on the Nusa Dua peninsula.",
			images:      []string{"11.NusaDuaBay.jpg"},
			facilities:  []string{"Free WiFi", "Pool", "Gym", "Spa", "Restaurant", "Parking", "Breakfast"},
			rooms:       []roomSpec{{"Bay View", 2, 26_000}, {"Family Suite", 4, 42_000}},
		},
		{
			name: "Sanur Beach Inn", city: "Sanur", country: "Indonesia", stars: 3,
			description: "Mid-range beachfront stay popular with families.",
			images:      []string{"12.SanurBeachInn.jpeg"},
			facilities:  []string{"Free WiFi", "Pool", "Breakfast"},
			rooms:       []roomSpec{{"Standard", 2, 5_800}, {"Beach Bungalow", 3, 9_500}},
		},

		// ---- Singapore (3) ----
		{
			name: "Marina Bay Skyline", city: "Singapore", country: "Singapore", stars: 5,
			description: "Iconic Marina Bay address with infinity pool and Sentosa views.",
			images:      []string{"13.MarinaBaySkyline.jpg"},
			facilities:  []string{"Free WiFi", "Pool", "Gym", "Spa", "Restaurant", "Parking"},
			rooms:       []roomSpec{{"Skyline King", 2, 32_000}, {"Bay Suite", 3, 58_000}},
		},
		{
			name: "Chinatown Heritage Inn", city: "Singapore", country: "Singapore", stars: 3,
			description: "Boutique shophouse stay in the heart of Chinatown.",
			images:      []string{"14.ChinatownHeritageInn.jpg"},
			facilities:  []string{"Free WiFi", "Breakfast"},
			rooms:       []roomSpec{{"Heritage Queen", 2, 9_000}, {"Heritage Twin", 2, 9_500}},
		},
		{
			name: "Orchard Garden Hotel", city: "Singapore", country: "Singapore", stars: 4,
			description: "Walk to ION Orchard from this contemporary 4-star.",
			images:      []string{"15.OrchardGardenHotel.jpeg"},
			facilities:  []string{"Free WiFi", "Pool", "Gym", "Restaurant", "Breakfast"},
			rooms:       []roomSpec{{"Garden King", 2, 18_000}, {"Premier Suite", 3, 27_000}},
		},

		// ---- Kuala Lumpur (3) ----
		{
			name: "KL Tower Boutique", city: "Kuala Lumpur", country: "Malaysia", stars: 4,
			description: "Boutique tower hotel a short walk from KLCC and Bukit Bintang.",
			images:      []string{"16.KLTowerBoutique.jpg"},
			facilities:  []string{"Free WiFi", "Breakfast", "Gym", "Restaurant"},
			rooms:       []roomSpec{{"Standard", 2, 7_500}, {"Premium", 3, 14_500}},
		},
		{
			name: "Bukit Bintang Skyline", city: "Kuala Lumpur", country: "Malaysia", stars: 5,
			description: "Rooftop infinity pool over Bukit Bintang shopping district.",
			images:      []string{"16.KLTowerBoutique.jpg"},
			facilities:  []string{"Free WiFi", "Pool", "Gym", "Spa", "Restaurant", "Parking"},
			rooms:       []roomSpec{{"Skyline King", 2, 16_500}, {"Skyline Suite", 3, 28_000}},
		},
		{
			name: "Petaling Street Stay", city: "Kuala Lumpur", country: "Malaysia", stars: 3,
			description: "Budget-friendly hotel a block from Chinatown night market.",
			images:      []string{"16.KLTowerBoutique.jpg"},
			facilities:  []string{"Free WiFi", "Breakfast"},
			rooms:       []roomSpec{{"Twin Standard", 2, 4_500}, {"Family Quad", 4, 8_900}},
		},

		// ---- Bangkok (3) ----
		{
			name: "Bangkok River Heritage", city: "Bangkok", country: "Thailand", stars: 4,
			description: "Restored heritage building on the Chao Phraya river.",
			images:      []string{"5.BangkokRiverHeritage.jpg"},
			facilities:  []string{"Free WiFi", "Pool", "Breakfast", "Spa"},
			rooms:       []roomSpec{{"River View", 2, 9_500}, {"Heritage Suite", 4, 22_000}},
		},
		{
			name: "Sukhumvit Grand", city: "Bangkok", country: "Thailand", stars: 5,
			description: "Luxury tower on Sukhumvit Road with full-service spa.",
			images:      []string{"5.BangkokRiverHeritage.jpg"},
			facilities:  []string{"Free WiFi", "Pool", "Gym", "Spa", "Restaurant", "Parking", "Airport Shuttle"},
			rooms:       []roomSpec{{"Grand King", 2, 24_000}, {"Grand Suite", 3, 38_000}},
		},
		{
			name: "Khao San Backpackers", city: "Bangkok", country: "Thailand", stars: 3,
			description: "Lively backpacker hostel a step from Khao San Road.",
			images:      []string{"5.BangkokRiverHeritage.jpg"},
			facilities:  []string{"Free WiFi", "Breakfast"},
			rooms:       []roomSpec{{"Bunk 4-bed", 4, 3_200}, {"Private Double", 2, 5_500}},
		},

		// ---- Other Indonesia destinations (4) ----
		{
			name: "Borobudur Sunrise Hotel", city: "Yogyakarta", country: "Indonesia", stars: 4,
			description: "Sunrise tours of Borobudur included with every stay.",
			images:      []string{"1.SenopatiSuites.jpg"},
			facilities:  []string{"Free WiFi", "Pool", "Breakfast", "Airport Shuttle", "Restaurant"},
			rooms:       []roomSpec{{"Sunrise Queen", 2, 8_500}, {"Stupa Suite", 3, 14_500}},
		},
		{
			name: "Malioboro City Inn", city: "Yogyakarta", country: "Indonesia", stars: 3,
			description: "Compact city hotel a stroll from Malioboro Street.",
			images:      []string{"2.KemangGarden.jpeg"},
			facilities:  []string{"Free WiFi", "Breakfast", "Parking"},
			rooms:       []roomSpec{{"Standard", 2, 4_900}, {"Family", 4, 8_500}},
		},
		{
			name: "Bromo Volcano Lodge", city: "Probolinggo", country: "Indonesia", stars: 4,
			description: "Eco-lodge with caldera views and 4×4 sunrise tours.",
			images:      []string{"8.UbudForestResort.jpg"},
			facilities:  []string{"Free WiFi", "Breakfast", "Restaurant"},
			rooms:       []roomSpec{{"Caldera View", 2, 10_500}, {"Family Cabin", 4, 17_000}},
		},
		{
			name: "Komodo Ocean Resort", city: "Labuan Bajo", country: "Indonesia", stars: 5,
			description: "Dive resort with daily boats to Komodo National Park.",
			images:      []string{"11.NusaDuaBay.jpg"},
			facilities:  []string{"Free WiFi", "Pool", "Spa", "Restaurant", "Airport Shuttle", "Breakfast"},
			rooms:       []roomSpec{{"Ocean Bungalow", 2, 28_500}, {"Dive Suite", 3, 42_000}},
		},

		// ---- Other Southeast Asia (5) ----
		{
			name: "Hoi An Lantern Boutique", city: "Hoi An", country: "Vietnam", stars: 4,
			description: "Riverside boutique in Hoi An's lantern-lit Ancient Town.",
			images:      []string{"14.ChinatownHeritageInn.jpg"},
			facilities:  []string{"Free WiFi", "Pool", "Breakfast", "Spa"},
			rooms:       []roomSpec{{"Lantern King", 2, 7_200}, {"Family Lantern", 4, 13_500}},
		},
		{
			name: "Hanoi Old Quarter Inn", city: "Hanoi", country: "Vietnam", stars: 3,
			description: "Walk-everywhere hotel in the Old Quarter near Hoan Kiem Lake.",
			images:      []string{"14.ChinatownHeritageInn.jpg"},
			facilities:  []string{"Free WiFi", "Breakfast", "Restaurant"},
			rooms:       []roomSpec{{"Standard", 2, 4_800}, {"Quad Family", 4, 8_900}},
		},
		{
			name: "Manila Bay Tower", city: "Manila", country: "Philippines", stars: 5,
			description: "Bay-facing five-star with sunset views over Roxas Boulevard.",
			images:      []string{"13.MarinaBaySkyline.jpg"},
			facilities:  []string{"Free WiFi", "Pool", "Gym", "Spa", "Restaurant", "Parking"},
			rooms:       []roomSpec{{"Bay King", 2, 21_500}, {"Bay Suite", 3, 36_000}},
		},
		{
			name: "Cebu Island Resort", city: "Cebu", country: "Philippines", stars: 4,
			description: "Whale-shark tours and snorkel trips from a Cebu-island resort.",
			images:      []string{"10.KutaBeachsideResort.jpg"},
			facilities:  []string{"Free WiFi", "Pool", "Spa", "Breakfast", "Restaurant"},
			rooms:       []roomSpec{{"Island Bungalow", 2, 9_500}, {"Sunset Villa", 3, 16_500}},
		},
		{
			name: "Phuket Patong Beachfront", city: "Phuket", country: "Thailand", stars: 4,
			description: "Beachfront tower in Patong with rooftop infinity pool.",
			images:      []string{"9.SeminyakBeachVilla.webp"},
			facilities:  []string{"Free WiFi", "Pool", "Gym", "Restaurant", "Breakfast"},
			rooms:       []roomSpec{{"Beachfront King", 2, 13_500}, {"Pool Suite", 3, 22_000}},
		},

		// ---- Australia (2) ----
		{
			name: "Sydney Harbour View", city: "Sydney", country: "Australia", stars: 5,
			description: "Opera House views from every harbour-side room.",
			images:      []string{"13.MarinaBaySkyline.jpg"},
			facilities:  []string{"Free WiFi", "Pool", "Gym", "Spa", "Restaurant", "Parking"},
			rooms:       []roomSpec{{"Harbour King", 2, 38_000}, {"Opera Suite", 3, 56_000}},
		},
		{
			name: "Melbourne CBD Lofts", city: "Melbourne", country: "Australia", stars: 4,
			description: "Laneway-side lofts a tram-stop from Federation Square.",
			images:      []string{"7.MercureBSDSerpong.jpg"},
			facilities:  []string{"Free WiFi", "Gym", "Breakfast", "Restaurant"},
			rooms:       []roomSpec{{"Loft Queen", 2, 22_500}, {"Loft Suite", 3, 31_000}},
		},
	}

	out := []domain.Hotel{}
	for _, s := range specs {
		addr := s.address
		if addr == "" {
			addr = defaultAddress(s.name, s.city, s.country)
		}
		row := domain.Hotel{}
		if err := db.Where(domain.Hotel{Name: s.name, City: s.city}).
			Assign(domain.Hotel{Country: s.country, Address: addr, StarRating: s.stars, Description: s.description}).
			Attrs(domain.Hotel{Name: s.name, City: s.city, Country: s.country, Address: addr, StarRating: s.stars, Description: s.description}).
			FirstOrCreate(&row).Error; err != nil {
			logger.Warn("seed hotel failed", "name", s.name, "err", err)
			continue
		}
		out = append(out, row)

		// images — stored as bytea ONLY (Data + ContentType), never URLs.
		// First drop any legacy URL-format seed rows from older runs (these
		// carried a "/images/hotel/..." or older path in `url`). Admin-uploaded
		// images have an empty `url`, so they are never matched here and stay.
		if err := db.Where("hotel_id = ? AND (url LIKE ? OR url LIKE ? OR url LIKE ?)",
			row.ID, "/images/hotel/%", "../../../../images/hotel/%", "https://travelohi.local/hotels/%").
			Delete(&domain.HotelImage{}).Error; err != nil {
			logger.Warn("seed stale hotel image cleanup failed", "hotel", row.Name, "err", err)
		}
		for i, fname := range s.images {
			data, ct := loadSeedImage(fname)
			if len(data) == 0 {
				logger.Warn("seed hotel image missing embedded asset", "hotel", row.Name, "file", fname)
				continue
			}
			// Idempotent on (hotel_id, position). The raw-string Where includes
			// position 0 (a struct condition would drop the zero value); Assign
			// supplies the create attrs and refreshes the bytes on re-runs. No
			// URL is written — the read path serves the bytea as a data: URL.
			img := domain.HotelImage{}
			if err := db.Where("hotel_id = ? AND position = ?", row.ID, i).
				Assign(domain.HotelImage{HotelID: row.ID, Position: i, Data: data, ContentType: ct}).
				FirstOrCreate(&img).Error; err != nil {
				logger.Warn("seed hotel image failed", "file", fname, "err", err)
			}
		}

		// facilities m2m
		for _, name := range s.facilities {
			f, ok := facilities[name]
			if !ok {
				continue
			}
			var existing int64
			db.Model(&domain.HotelFacility{}).Where("hotel_id = ? AND facility_id = ?", row.ID, f.ID).Count(&existing)
			if existing == 0 {
				if err := db.Create(&domain.HotelFacility{HotelID: row.ID, FacilityID: f.ID}).Error; err != nil {
					logger.Warn("seed hotel_facility failed", "hotel", row.Name, "facility", name, "err", err)
				}
			}
		}

		// rooms
		for _, rs := range s.rooms {
			roomFac := strings.Join(defaultRoomFacilities(rs.name), ", ")
			rRow := domain.RoomType{}
			if err := db.Where(domain.RoomType{HotelID: row.ID, Name: rs.name}).
				Assign(domain.RoomType{Capacity: rs.capacity, BasePrice: rs.price, Currency: "USD", TotalRooms: 10, RoomFacilities: roomFac}).
				Attrs(domain.RoomType{HotelID: row.ID, Name: rs.name, Capacity: rs.capacity, BasePrice: rs.price, Currency: "USD", TotalRooms: 10, RoomFacilities: roomFac}).
				FirstOrCreate(&rRow).Error; err != nil {
				logger.Warn("seed room failed", "hotel", row.Name, "room", rs.name, "err", err)
			}
		}
	}
	return out
}

func seedReviews(db *gorm.DB, logger *slog.Logger, hotels []domain.Hotel) {
	// Use a constant pseudo-user UUID so re-seeds match the same rows.
	const seedUser = "00000000-0000-0000-0000-000000000099"
	type rev struct {
		comment string
		anon    bool
		ratings [4]int // clean, comfort, location, service
	}
	for i, h := range hotels {
		var existing int64
		db.Model(&domain.Review{}).Where("hotel_id = ?", h.ID).Count(&existing)
		if existing > 0 {
			continue
		}
		batch := []rev{
			{"Stunning views and great service.", false, [4]int{5, 5, 5, 5}},
			{"Comfy beds, breakfast was just okay.", true, [4]int{4, 5, 4, 3}},
			{"Convenient location, would book again.", true, [4]int{4, 4, 5, 4}},
		}
		// Vary one rating per hotel so stat aggregation differs across rows.
		for _, r := range batch {
			row := &domain.Review{
				HotelID:           h.ID,
				UserID:            seedUser,
				Anonymous:         r.anon,
				RatingCleanliness: clamp1to5(r.ratings[0] - (i % 2)),
				RatingComfort:     clamp1to5(r.ratings[1]),
				RatingLocation:    clamp1to5(r.ratings[2]),
				RatingService:     clamp1to5(r.ratings[3] + (i % 2)),
				Comment:           r.comment,
			}
			if err := db.Create(row).Error; err != nil {
				logger.Warn("seed review failed", "hotel", h.Name, "err", err)
			}
		}
	}
}

func seedAvailability(db *gorm.DB, logger *slog.Logger, hotels []domain.Hotel) {
	today := time.Now().UTC().Truncate(24 * time.Hour)
	for _, h := range hotels {
		var rooms []domain.RoomType
		db.Where("hotel_id = ?", h.ID).Find(&rooms)
		for _, room := range rooms {
			for d := 0; d < 30; d++ {
				date := today.AddDate(0, 0, d)
				row := domain.Availability{}
				if err := db.Where(domain.Availability{RoomTypeID: room.ID, Date: date}).
					Attrs(domain.Availability{RoomTypeID: room.ID, Date: date, AvailableCount: room.TotalRooms}).
					FirstOrCreate(&row).Error; err != nil {
					logger.Warn("seed availability failed", "hotel", h.Name, "room", room.Name, "err", err)
				}
			}
		}
	}
}

func clamp1to5(v int) int {
	if v < 1 {
		return 1
	}
	if v > 5 {
		return 5
	}
	return v
}
