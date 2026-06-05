package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/travelohi/services/hotel/internal/cache"
	"github.com/travelohi/services/hotel/internal/domain"
	"github.com/travelohi/services/hotel/internal/handler"
	"github.com/travelohi/services/hotel/internal/interceptor"
	authpb "github.com/travelohi/services/hotel/internal/pb/auth"
	bookingpb "github.com/travelohi/services/hotel/internal/pb/booking"
	pb "github.com/travelohi/services/hotel/internal/pb/hotel"
	userpb "github.com/travelohi/services/hotel/internal/pb/user"
	"github.com/travelohi/services/hotel/internal/repository"
	"github.com/travelohi/services/hotel/internal/seed"
	"github.com/travelohi/services/hotel/internal/service"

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

// dialUser connects to user-service so reviews can be enriched with the
// reviewer's name + avatar (GetPublicProfiles). Best-effort: on failure we
// return nil and reviews still render with a fallback label.
func dialUser(logger *slog.Logger) userpb.UserServiceClient {
	addr := env("USER_SERVICE_ADDR", "user-service:9002")
	cc, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Warn("user-service dial failed", "addr", addr, "err", err)
		return nil
	}
	logger.Info("user-service client configured", "addr", addr)
	return userpb.NewUserServiceClient(cc)
}

// dialBooking connects to booking-service so a review can be verified against
// the caller's own paid + completed hotel booking (GetOrder). On failure the
// client is nil and SubmitReview returns Unavailable (reviews require it).
func dialBooking(logger *slog.Logger) bookingpb.BookingServiceClient {
	addr := env("BOOKING_SERVICE_ADDR", "booking-service:9005")
	cc, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Warn("booking-service dial failed", "addr", addr, "err", err)
		return nil
	}
	logger.Info("booking-service client configured", "addr", addr)
	return bookingpb.NewBookingServiceClient(cc)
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
	// Partial unique index: one review per booked order item. Partial (WHERE
	// order_item_id <> '') so the many seed/legacy reviews with an empty
	// order_item_id don't collide. This is the hard backstop behind the
	// service-level duplicate check.
	if err := db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS uniq_reviews_order_item ON reviews (order_item_id) WHERE order_item_id <> ''`).Error; err != nil {
		logger.Warn("reviews order_item_id unique index setup skipped", "err", err)
	}
	seed.Run(db, logger)

	mcAddr := env("MEMCACHED_HOST", "memcached") + ":" + env("MEMCACHED_PORT", "11211")
	cc := cache.New(mcAddr)
	logger.Info("memcached configured", "addr", mcAddr)

	authCli := dialAuth(logger)
	userCli := dialUser(logger)
	bookingCli := dialBooking(logger)

	hotelRepo := repository.NewHotelRepository(db)
	roomRepo := repository.NewRoomRepository(db)
	reviewRepo := repository.NewReviewRepository(db)
	availRepo := repository.NewAvailabilityRepository(db)
	facilityRepo := repository.NewFacilityRepository(db)
	svc := service.NewHotelService(service.Deps{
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

	pb.RegisterHotelServiceServer(srv, handler.NewHotelHandler(svc, userCli, bookingCli))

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
