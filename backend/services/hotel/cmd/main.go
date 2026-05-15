package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/travelohi/backend/services/hotel/internal/cache"
	"github.com/travelohi/backend/services/hotel/internal/domain"
	"github.com/travelohi/backend/services/hotel/internal/handler"
	"github.com/travelohi/backend/services/hotel/internal/interceptor"
	authpb "github.com/travelohi/backend/services/hotel/internal/pb/auth"
	pb "github.com/travelohi/backend/services/hotel/internal/pb/hotel"
	"github.com/travelohi/backend/services/hotel/internal/repository"
	"github.com/travelohi/backend/services/hotel/internal/seed"
	"github.com/travelohi/backend/services/hotel/internal/service"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func env(key, def string) string {
	if env := os.Getenv(key); env != "" {
		return env
	}
	return def
}

func dbName() string {
	if env := os.Getenv("DB_NAME"); env != "" {
		return env
	}
	return env("POSTGRES_DB", "hotel_db")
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

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	port := env("GRPC_PORT", "9004")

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

	if err := db.Exec("CREATE EXTENSION IF NOT EXISTS pgcrypto").Error; err != nil {
		logger.Warn("pgcrypto extension setup failed", "err", err)
	}
	if err := db.AutoMigrate(
		&domain.Hotel{}, &domain.HotelImage{}, &domain.RoomType{},
		&domain.Facility{}, &domain.HotelFacility{}, &domain.Review{},
		&domain.Availability{},
	); err != nil {
		logger.Error("auto-migrate failed", "err", err)
		os.Exit(1)
	}
	seed.Run(db, logger)

	mcAddr := env("MEMCACHED_HOST", "memcached") + ":" + env("MEMCACHED_PORT", "11211")
	cc := cache.New(mcAddr)
	logger.Info("memcached configured", "addr", mcAddr)

	authCli := dialAuth(logger)

	hotelRepo := repository.NewHotelRepository(db)
	roomRepo := repository.NewRoomRepository(db)
	reviewRepo := repository.NewReviewRepository(db)
	availRepo := repository.NewAvailabilityRepository(db)
	facilityRepo := repository.NewFacilityRepository(db)
	svc := service.NewHotelService(service.Dependencies{
		Hotels:   hotelRepo,
		Rooms:    roomRepo,
		Reviews:  reviewRepo,
		Avail:    availRepo,
		Facility: facilityRepo,
		Cache:    cc,
		Logger:   logger,
	})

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

	pb.RegisterHotelServiceServer(srv, handler.NewHotelHandler(svc))

	hs := health.NewServer()
	hs.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(srv, hs)
	reflection.Register(srv)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("hotel-service listening", "port", port)
		if err := srv.Serve(lis); err != nil {
			logger.Error("grpc serve error", "err", err)
		}
	}()

	<-ctx.Done()
	logger.Info("shutdown signal received, gracefully stopping")
	srv.GracefulStop()
	logger.Info("hotel-service stopped")
}
