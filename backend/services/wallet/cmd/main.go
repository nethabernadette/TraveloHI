package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/travelohi/services/wallet/internal/cache"
	"github.com/travelohi/services/wallet/internal/domain"
	"github.com/travelohi/services/wallet/internal/handler"
	"github.com/travelohi/services/wallet/internal/interceptor"
	authpb "github.com/travelohi/services/wallet/internal/pb/auth"
	walletpb "github.com/travelohi/services/wallet/internal/pb/wallet"
	"github.com/travelohi/services/wallet/internal/repository"
	"github.com/travelohi/services/wallet/internal/service"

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

func dbName() string {
	if v := os.Getenv("DB_NAME"); v != "" {
		return v
	}
	return env("POSTGRES_DB", "wallet_db")
}

func openDB(logger *slog.Logger) *gorm.DB {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		env("POSTGRES_HOST", "postgres"),
		env("POSTGRES_PORT", "5432"),
		env("POSTGRES_USER", "travelohi"),
		env("POSTGRES_PASSWORD", "travelohi"),
		dbName(),
	)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Error("postgres connection failed", "err", err)
		os.Exit(1)
	}
	logger.Info("postgres connected", "db", dbName())
	return db
}

func dialAuth(logger *slog.Logger) authpb.AuthServiceClient {
	addr := env("AUTH_SERVICE_ADDR", "auth-service:9001")
	cc, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Warn("auth-service dial failed", "addr", addr, "err", err)
		return nil
	}
	logger.Info("auth-service client configured", "addr", addr)
	return authpb.NewAuthServiceClient(cc)
}

// seedCoupons inserts a couple of demo codes so RedeemCoupon has something to
// match in test/demo runs. Re-running is a no-op.
func seedCoupons(db *gorm.DB, logger *slog.Logger) {
	expires := time.Now().AddDate(1, 0, 0).UTC()
	seed := []domain.Coupon{
		{Code: "WELCOME50", Amount: 5_000, Currency: "USD", MaxRedemptions: 10_000, ExpiresAt: &expires},
		{Code: "SAVE10", Amount: 1_000, Currency: "USD", MaxRedemptions: 10_000, ExpiresAt: &expires},
	}
	for _, c := range seed {
		row := domain.Coupon{}
		if err := db.Where(domain.Coupon{Code: c.Code}).Attrs(c).FirstOrCreate(&row).Error; err != nil {
			logger.Warn("seed coupon failed", "code", c.Code, "err", err)
		}
	}
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	port := env("GRPC_PORT", "9006")

	db := openDB(logger)
	if err := db.Exec("CREATE EXTENSION IF NOT EXISTS pgcrypto").Error; err != nil {
		logger.Warn("pgcrypto extension setup failed", "err", err)
	}
	if err := db.AutoMigrate(&domain.LedgerEntry{}, &domain.Coupon{}, &domain.CouponRedemption{}); err != nil {
		logger.Error("auto-migrate failed", "err", err)
		os.Exit(1)
	}
	seedCoupons(db, logger)

	mcAddr := env("MEMCACHED_HOST", "memcached") + ":" + env("MEMCACHED_PORT", "11211")
	cc := cache.New(mcAddr)
	logger.Info("memcached configured", "addr", mcAddr)

	defaultCurrency := env("WALLET_DEFAULT_CURRENCY", "USD")
	initial := int64(100_000)
	if v := os.Getenv("WALLET_INITIAL_AMOUNT"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n > 0 {
			initial = n
		}
	}

	ledgerRepo := repository.NewLedgerRepository(db)
	couponRepo := repository.NewCouponRepository(db)
	svc := service.NewWalletService(service.Deps{
		Ledger:          ledgerRepo,
		Coupons:         couponRepo,
		Cache:           cc,
		Logger:          logger,
		DefaultCurrency: defaultCurrency,
		InitialAmount:   initial,
	})

	authCli := dialAuth(logger)

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		logger.Error("failed to listen", "err", err)
		os.Exit(1)
	}

	srv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptor.Recovery(logger),
			interceptor.Logging(logger),
			interceptor.Auth(authCli),
		),
	)

	walletpb.RegisterWalletServiceServer(srv, handler.NewWalletHandler(svc, defaultCurrency))

	hs := health.NewServer()
	hs.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(srv, hs)
	reflection.Register(srv)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("wallet-service listening", "port", port)
		if err := srv.Serve(lis); err != nil {
			logger.Error("grpc serve error", "err", err)
		}
	}()

	<-ctx.Done()
	logger.Info("shutdown signal received, gracefully stopping")
	srv.GracefulStop()
	logger.Info("wallet-service stopped")
}
