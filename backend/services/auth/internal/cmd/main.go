package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/travelohi/services/auth/internal/internal/domain"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}

	return def
}

func openDB(logger *slog.Logger) *gorm.DB {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		env("POSTGRES_HOST", "postgres"),
		env("POSTGRES_PORT", "5432"),
		env("POSTGRES_USER", "postgres"),
		env("POSTGRES_PASSWORD", "postgres"),
		env("DB_NAME", "auth_db"),
	)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Warn("Postgres connection failed, continuing without DB", "err", err)
		return nil
	}

	logger.Info("Postgres connected", "db", env("DB_NAME", "auth_db"))
	return db
}

func seedSecurityQuestions(db *gorm.DB, logger *slog.Logger) {
	seed := []domain.SecurityQuestion{
		{ID: 1, Text: "What is your favorite childhood pet's name?"},
		{ID: 2, Text: "In which city where you born?"},
		{ID: 3, Text: "What is the name of your favorite book or movie?"},
		{ID: 4, Text: "What is the name of the elementary school you attended?"},
		{ID: 5, Text: "What is the model of your first car?"},
	}

	for _, q := range seed {
		row := domain.SecurityQuestion{}
		if err := db.Where(domain.SecurityQuestion{ID: q.ID}).Attrs(q).FirstOrCreate(&row).Error; err != nil {
			logger.Warn("Failed to seed security question", "id", q.ID, "err", err)
		}
	}
}

func main(){
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	// port := env("GRPC_PORT", "9001")

	db := openDB(logger)
	if db != nil {
		if err := db.Exec("CREATE EXTENSION IF NOT EXISTS citext").Error; err != nil {
			logger.Warn("citext extension setup failed", "err", err)
		}

		if err := db.Exec("CREATE EXTENSION IF NOT EXISTS pgcrypto").Error; err != nil {
			logger.Warn("pgcrypto extension setup failed", "err", err)
		}

		if err := db.AutoMigrate(
			&domain.User{},
			&domain.ActiveSession{},
			&domain.BannedEmail{},
			&domain.SecurityQuestion{},
			&domain.OTPCode{},
			&domain.RefreshToken{},
		); err != nil {
			logger.Warn("auto-migrate failed", "err", err)
		} 

		if err := db.Exec("ALTER TABLE otp_codes ALTER COLUMN reset_token TYPE text USING reset_token::text").Error; err != nil {
			logger.Warn("otp_codes.reset_token type fix skipped", "err", err)
		}
		seedSecurityQuestions(db, logger)
	}
}