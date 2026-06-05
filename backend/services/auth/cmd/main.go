package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/travelohi/services/auth/internal/cache"
	"github.com/travelohi/services/auth/internal/domain"
	"github.com/travelohi/services/auth/internal/handler"
	"github.com/travelohi/services/auth/internal/interceptor"
	authpb "github.com/travelohi/services/auth/internal/pb/auth"
	emailpb "github.com/travelohi/services/auth/internal/pb/email"
	userpb "github.com/travelohi/services/auth/internal/pb/user"
	walletpb "github.com/travelohi/services/auth/internal/pb/wallet"
	"github.com/travelohi/services/auth/internal/repository"
	"github.com/travelohi/services/auth/internal/service"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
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
		logger.Warn("postgres connection failed, continuing without DB", "err", err)
		return nil
	}
	logger.Info("postgres connected", "db", env("DB_NAME", "auth_db"))
	return db
}

func dialPeer(logger *slog.Logger, name, addr string) *grpc.ClientConn {
	cc, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Warn("peer dial failed; continuing without client", "peer", name, "addr", addr, "err", err)
		return nil
	}
	logger.Info("peer client configured", "peer", name, "addr", addr)
	return cc
}

// seedSecurityQuestions inserts the canonical 5 questions. Idempotent and
// safe to run on every boot. This + the AutoMigrate above are the single
// source of truth for the auth_db schema and the security-question catalog
// (there's no separate SQL migration runner).
//
// We use Assign (not Attrs) so the Text is updated even for rows that already
// exist — this lets us correct the question wording on a redeploy without
// wiping the table. (Attrs only applies its values on INSERT.)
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
		if err := db.Where(domain.SecurityQuestion{ID: q.ID}).Assign(domain.SecurityQuestion{Text: q.Text}).FirstOrCreate(&row).Error; err != nil {
			logger.Warn("seed security question failed", "id", q.ID, "err", err)
		}
	}
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	port := env("GRPC_PORT", "9001")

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
		// AutoMigrate doesn't widen column types, so this ALTER fixes
		// envs that were created when otp_codes.reset_token was uuid.
		if err := db.Exec("ALTER TABLE otp_codes ALTER COLUMN reset_token TYPE text USING reset_token::text").Error; err != nil {
			logger.Warn("otp_codes.reset_token type fix skipped", "err", err)
		}
		// Force the activation column default to FALSE. Envs created with the
		// old `default:true` would otherwise keep auto-activating new accounts
		// (GORM omits the zero-value false on insert → DB default applies). New
		// accounts must start unactivated; activation flips the flag explicitly.
		if err := db.Exec("ALTER TABLE users ALTER COLUMN is_activated SET DEFAULT false").Error; err != nil {
			logger.Warn("users.is_activated default fix skipped", "err", err)
		}
		seedSecurityQuestions(db, logger)
	}

	var emailCli emailpb.EmailServiceClient
	var userCli userpb.UserServiceClient
	var walletCli walletpb.WalletServiceClient
	if cc := dialPeer(logger, "email-service", env("EMAIL_SERVICE_ADDR", "email-service:9010")); cc != nil {
		emailCli = emailpb.NewEmailServiceClient(cc)
	}
	if cc := dialPeer(logger, "user-service", env("USER_SERVICE_ADDR", "user-service:9002")); cc != nil {
		userCli = userpb.NewUserServiceClient(cc)
	}
	if cc := dialPeer(logger, "wallet-service", env("WALLET_SERVICE_ADDR", "wallet-service:9006")); cc != nil {
		walletCli = walletpb.NewWalletServiceClient(cc)
	}

	mcAddr := env("MEMCACHED_HOST", "memcached") + ":" + env("MEMCACHED_PORT", "11211")
	cc := cache.New(mcAddr)
	logger.Info("memcached configured", "addr", mcAddr)

	recapBypass := strings.EqualFold(os.Getenv("RECAPTCHA_BYPASS"), "true") || os.Getenv("RECAPTCHA_BYPASS") == "1"
	recap := service.NewRecaptchaVerifierWithBypass(os.Getenv("RECAPTCHA_SECRET_KEY"), recapBypass)
	if recapBypass {
		logger.Warn("RECAPTCHA_BYPASS=true — siteverify is disabled (dev only, do NOT ship to prod)")
	}

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		logger.Error("failed to listen", "port", port, "err", err)
		os.Exit(1)
	}

	if db == nil {
		logger.Error("DB unavailable; auth-service cannot serve")
		os.Exit(1)
	}

	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	bannedRepo := repository.NewBannedEmailRepository(db)
	otpRepo := repository.NewOTPRepository(db)
	refreshRepo := repository.NewRefreshTokenRepository(db)
	questionRepo := repository.NewSecurityQuestionRepository(db)
	authSvc := service.NewAuthService(service.Deps{
		Users:     userRepo,
		Sessions:  sessionRepo,
		Banned:    bannedRepo,
		OTPs:      otpRepo,
		Refresh:   refreshRepo,
		Questions: questionRepo,
		EmailCli:  emailCli,
		UserCli:   userCli,
		WalletCli: walletCli,
		Recaptcha: recap,
		Cache:     cc,
		Logger:    logger,
	})

	srv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptor.Recovery(logger),
			interceptor.Logging(logger),
			interceptor.Auth(authSvc),
		),
	)

	hs := health.NewServer()
	hs.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(srv, hs)
	reflection.Register(srv)

	authpb.RegisterAuthServiceServer(srv, handler.NewAuthHandler(authSvc))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("auth-service listening", "port", port)
		if err := srv.Serve(lis); err != nil {
			logger.Error("grpc serve error", "err", err)
		}
	}()

	<-ctx.Done()
	logger.Info("shutdown signal received, gracefully stopping")
	srv.GracefulStop()
	logger.Info("auth-service stopped")
}
