// Package seed populates flight_db with a small but realistic dataset so
// grpcurl + the upcoming frontend have something to render. Idempotent —
// re-running picks up only the rows that don't already exist.
package seed

import (
	"crypto/sha1"
	"encoding/hex"
	"log/slog"
	"time"

	"github.com/travelohi/services/flight/internal/domain"
	"gorm.io/gorm"
)

func Run(db *gorm.DB, logger *slog.Logger) {
	airlines := seedAirlines(db, logger)
	airports := seedAirports(db, logger)
	if len(airlines) == 0 || len(airports) == 0 {
		logger.Warn("seed: missing prerequisite rows, skipping flights")
		return
	}
	seedFlightsSeatsAndLuggage(db, logger, airlines, airports)
	seedPopular(db, logger, airports)
}

func seedAirlines(db *gorm.DB, logger *slog.Logger) map[string]domain.Airline {
	// Logos are referenced by embedded filename only — no URLs. They're stored
	// as bytea (LogoData + LogoContentType), the same shape admin uploads use.
	want := []struct{ code, name, logoFile string }{
		{"GA", "Garuda Indonesia", "1.GarudaIndonesia.png"},
		{"QZ", "Indonesia AirAsia", "2.AirAsia.png"},
		{"JT", "Lion Air", "3.LionAir.png"},
		{"SQ", "Singapore Airlines", "4.SingaporeAirlines.png"},
		{"MH", "Malaysia Airlines", "5.MalaysiaAirlines.png"},
		{"TG", "Thai Airways", "6.ThaiAirlines.png"},
	}
	out := map[string]domain.Airline{}
	for _, a := range want {
		data, ct := loadSeedImage(a.logoFile)
		if len(data) == 0 {
			logger.Warn("seed airline logo missing embedded asset", "code", a.code, "file", a.logoFile)
		}
		row := domain.Airline{}
		if err := db.Where(domain.Airline{Code: a.code}).
			Assign(domain.Airline{Name: a.name, LogoData: data, LogoContentType: ct}).
			Attrs(domain.Airline{Code: a.code, Name: a.name, LogoData: data, LogoContentType: ct}).
			FirstOrCreate(&row).Error; err != nil {
			logger.Warn("seed airline failed", "code", a.code, "err", err)
			continue
		}
		// Pure bytea — clear any legacy LogoURL carried by older seed rows.
		// (Assign skips the empty string as a zero value, so set it explicitly.)
		if row.LogoURL != "" {
			if err := db.Model(&domain.Airline{}).Where("code = ?", a.code).Update("logo_url", "").Error; err != nil {
				logger.Warn("seed airline logo_url clear failed", "code", a.code, "err", err)
			}
			row.LogoURL = ""
		}
		out[row.Code] = row
	}
	return out
}

func seedAirports(db *gorm.DB, logger *slog.Logger) map[string]domain.Airport {
	want := []domain.Airport{
		{Code: "CGK", Name: "Soekarno-Hatta Intl", City: "Jakarta", Country: "Indonesia"},
		{Code: "DPS", Name: "Ngurah Rai Intl", City: "Denpasar", Country: "Indonesia"},
		{Code: "SUB", Name: "Juanda Intl", City: "Surabaya", Country: "Indonesia"},
		{Code: "JOG", Name: "Yogyakarta Intl", City: "Yogyakarta", Country: "Indonesia"},
		{Code: "MES", Name: "Kualanamu Intl", City: "Medan", Country: "Indonesia"},
		{Code: "SIN", Name: "Changi", City: "Singapore", Country: "Singapore"},
		{Code: "KUL", Name: "Kuala Lumpur Intl", City: "Kuala Lumpur", Country: "Malaysia"},
		{Code: "BKK", Name: "Suvarnabhumi", City: "Bangkok", Country: "Thailand"},
		{Code: "HKG", Name: "Hong Kong Intl", City: "Hong Kong", Country: "Hong Kong"},
		{Code: "NRT", Name: "Narita Intl", City: "Tokyo", Country: "Japan"},
		{Code: "SYD", Name: "Kingsford Smith", City: "Sydney", Country: "Australia"},
	}
	out := map[string]domain.Airport{}
	for _, a := range want {
		row := domain.Airport{}
		if err := db.Where(domain.Airport{Code: a.Code}).Attrs(a).FirstOrCreate(&row).Error; err != nil {
			logger.Warn("seed airport failed", "code", a.Code, "err", err)
			continue
		}
		out[row.Code] = row
	}
	return out
}

type flightSpec struct {
	airline      string
	flightNumber string
	origin       string
	dest         string
	departOffset time.Duration // from baseline
	duration     time.Duration
	transits     int
	basePrice    int64 // minor units USD
}

func seedFlightsSeatsAndLuggage(db *gorm.DB, logger *slog.Logger, airlines map[string]domain.Airline, airports map[string]domain.Airport) {
	// Baseline anchored 12h from now so flights are always "in the future" for
	// any date-based search. Each flight gets a deterministic departOffset so
	// re-seeds produce the same dataset.
	baseline := time.Now().UTC().Truncate(time.Hour).Add(12 * time.Hour)

	specs := []flightSpec{
		{"GA", "GA-101", "CGK", "DPS", 0, 100 * time.Minute, 0, 8_500},
		{"GA", "GA-102", "DPS", "CGK", 6 * time.Hour, 105 * time.Minute, 0, 8_700},
		{"GA", "GA-201", "CGK", "SIN", 2 * time.Hour, 110 * time.Minute, 0, 14_500},
		{"GA", "GA-303", "CGK", "NRT", 4 * time.Hour, 460 * time.Minute, 1, 78_000},
		{"QZ", "QZ-401", "CGK", "DPS", 1 * time.Hour, 105 * time.Minute, 0, 5_200},
		{"QZ", "QZ-402", "DPS", "CGK", 8 * time.Hour, 110 * time.Minute, 0, 5_400},
		{"QZ", "QZ-510", "CGK", "KUL", 3 * time.Hour, 130 * time.Minute, 0, 9_900},
		{"QZ", "QZ-601", "CGK", "BKK", 5 * time.Hour, 200 * time.Minute, 1, 12_500},
		{"JT", "JT-701", "CGK", "SUB", 30 * time.Minute, 90 * time.Minute, 0, 4_500},
		{"JT", "JT-702", "SUB", "CGK", 7 * time.Hour, 95 * time.Minute, 0, 4_700},
		{"JT", "JT-703", "CGK", "JOG", 90 * time.Minute, 80 * time.Minute, 0, 4_200},
		{"JT", "JT-810", "CGK", "MES", 2 * time.Hour, 145 * time.Minute, 0, 7_500},
		{"SQ", "SQ-950", "SIN", "CGK", 4 * time.Hour, 115 * time.Minute, 0, 16_500},
		{"SQ", "SQ-021", "SIN", "NRT", 5 * time.Hour, 420 * time.Minute, 0, 89_900},
		{"SQ", "SQ-302", "SIN", "HKG", 6 * time.Hour, 230 * time.Minute, 0, 24_000},
		{"MH", "MH-720", "KUL", "CGK", 3 * time.Hour, 130 * time.Minute, 0, 9_500},
		{"MH", "MH-150", "KUL", "HKG", 4 * time.Hour, 230 * time.Minute, 0, 22_000},
		{"MH", "MH-360", "KUL", "SYD", 10 * time.Hour, 510 * time.Minute, 1, 95_000},
		{"TG", "TG-431", "BKK", "CGK", 5 * time.Hour, 215 * time.Minute, 0, 14_500},
		{"TG", "TG-630", "BKK", "HKG", 7 * time.Hour, 165 * time.Minute, 0, 19_900},
		{"TG", "TG-991", "BKK", "SYD", 12 * time.Hour, 555 * time.Minute, 1, 92_500},
	}

	for _, s := range specs {
		airline, okA := airlines[s.airline]
		origin, okO := airports[s.origin]
		dest, okD := airports[s.dest]
		if !okA || !okO || !okD {
			logger.Warn("seed flight skipped — missing reference", "flight", s.flightNumber)
			continue
		}

		depart := baseline.Add(s.departOffset)
		arrive := depart.Add(s.duration)

		// Use (flight_number, departure_at) as our natural-key for idempotency.
		var existing domain.Flight
		err := db.Where("flight_number = ? AND departure_at = ?", s.flightNumber, depart).First(&existing).Error
		if err == nil {
			continue
		}

		f := domain.Flight{
			AirlineID:       airline.ID,
			FlightNumber:    s.flightNumber,
			OriginAirportID: origin.ID,
			DestAirportID:   dest.ID,
			DepartureAt:     depart,
			ArrivalAt:       arrive,
			TransitCount:    s.transits,
			BasePrice:       s.basePrice,
			Currency:        "USD",
			TotalSeats:      30,
		}
		if err := db.Create(&f).Error; err != nil {
			logger.Warn("seed flight insert failed", "flight", s.flightNumber, "err", err)
			continue
		}
		seedSeatsForFlight(db, logger, f)
		seedLuggageForFlight(db, logger, f)
	}
}

func seedSeatsForFlight(db *gorm.DB, logger *slog.Logger, f domain.Flight) {
	rows := 5
	cols := []string{"A", "B", "C", "D", "E", "F"}
	taken := deterministicTakenSet(f.ID, rows*len(cols)/3) // ~33% taken
	var seats []domain.Seat
	for r := 1; r <= rows; r++ {
		for _, c := range cols {
			class := "ECONOMY"
			addon := int64(0)
			if r == 1 {
				class = "BUSINESS"
				addon = 4_000
			}
			seats = append(seats, domain.Seat{
				FlightID:   f.ID,
				Row:        r,
				Col:        c,
				Class:      class,
				PriceAddon: addon,
				IsTaken:    taken[seatKey(r, c)],
			})
		}
	}
	if err := db.Create(&seats).Error; err != nil {
		logger.Warn("seed seats failed", "flight", f.ID, "err", err)
	}
}

func seedLuggageForFlight(db *gorm.DB, logger *slog.Logger, f domain.Flight) {
	opts := []domain.LuggageAddon{
		{FlightID: f.ID, WeightKG: 10, Price: 500, Currency: "USD"},
		{FlightID: f.ID, WeightKG: 20, Price: 900, Currency: "USD"},
		{FlightID: f.ID, WeightKG: 30, Price: 1_500, Currency: "USD"},
	}
	if err := db.Create(&opts).Error; err != nil {
		logger.Warn("seed luggage failed", "flight", f.ID, "err", err)
	}
}

func seedPopular(db *gorm.DB, logger *slog.Logger, airports map[string]domain.Airport) {
	rank := []string{"DPS", "SIN", "BKK", "KUL", "NRT"}
	for i, code := range rank {
		a, ok := airports[code]
		if !ok {
			continue
		}
		row := domain.PopularDestination{}
		if err := db.Where(domain.PopularDestination{AirportID: a.ID}).
			Attrs(domain.PopularDestination{AirportID: a.ID, Rank: i + 1}).
			FirstOrCreate(&row).Error; err != nil {
			logger.Warn("seed popular failed", "airport", code, "err", err)
		}
	}
}

func seatKey(row int, col string) string { return col + "-" + intToStr(row) }

// deterministicTakenSet picks ~`count` seats to mark as taken using sha1(flightID)
// so the same flight always shows the same map; useful for repeat demos.
func deterministicTakenSet(flightID string, count int) map[string]bool {
	out := map[string]bool{}
	sum := sha1.Sum([]byte(flightID))
	hexSum := hex.EncodeToString(sum[:])
	cols := []string{"A", "B", "C", "D", "E", "F"}
	rows := 5
	for i := 0; i < count && i*2+1 < len(hexSum); i++ {
		r := int(hexSum[i*2])%rows + 1
		c := cols[int(hexSum[i*2+1])%len(cols)]
		out[seatKey(r, c)] = true
	}
	return out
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
