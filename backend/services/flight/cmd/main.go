package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/travelohi/services/flight/internal/cache"
	"github.com/travelohi/services/flight/internal/domain"
	"github.com/travelohi/services/flight/internal/handler"
	"github.com/travelohi/services/flight/internal/interceptor"
	authpb "github.com/travelohi/services/flight/internal/pb/auth"
	pb "github.com/travelohi/services/flight/internal/pb/flight"
	"github.com/travelohi/services/flight/internal/repository"
	"github.com/travelohi/services/flight/internal/seed"
	"github.com/travelohi/services/flight/internal/service"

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
	return env("POSTGRES_DB", "flight_db")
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

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	port := env("GRPC_PORT", "9003")

	db := openDB(logger)

	if err := db.Exec("CREATE EXTENSION IF NOT EXISTS pgcrypto").Error; err != nil {
		logger.Warn("pgcrypto extension setup failed", "err", err)
	}
	if err := db.AutoMigrate(
		&domain.Airline{},
		&domain.Airport{},
		&domain.Flight{},
		&domain.Seat{},
		&domain.LuggageAddon{},
		&domain.PopularDestination{},
	); err != nil {
		logger.Error("auto-migrate failed", "err", err)
		os.Exit(1)
	}
	seed.Run(db, logger)

	mcAddr := env("MEMCACHED_HOST", "memcached") + ":" + env("MEMCACHED_PORT", "11211")
	cc := cache.New(mcAddr)
	logger.Info("memcached configured", "addr", mcAddr)

	flightRepo := repository.NewFlightRepository(db)
	seatRepo := repository.NewSeatRepository(db)
	luggageRepo := repository.NewLuggageRepository(db)
	airlineRepo := repository.NewAirlineRepository(db)
	airportRepo := repository.NewAirportRepository(db)
	popularRepo := repository.NewPopularRepository(db)
	svc := service.NewFlightService(service.Deps{
		Flights:  flightRepo,
		Seats:    seatRepo,
		Luggage:  luggageRepo,
		Airlines: airlineRepo,
		Airports: airportRepo,
		Popular:  popularRepo,
		Cache:    cc,
		Logger:   logger,
	})

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		logger.Error("failed to listen", "err", err)
		os.Exit(1)
	}

	// auth-service is only needed for the admin-only InsertAirline RPC; if the
	// dial fails (e.g. auth-service offline), the Auth interceptor falls back
	// to `codes.Unavailable` on that one method while leaving public reads
	// fully functional.
	var authCli authpb.AuthServiceClient
	if cc, err := grpc.NewClient(env("AUTH_SERVICE_ADDR", "auth-service:9001"), grpc.WithTransportCredentials(insecure.NewCredentials())); err == nil {
		authCli = authpb.NewAuthServiceClient(cc)
		logger.Info("peer client configured", "peer", "auth-service")
	} else {
		logger.Warn("auth-service dial failed", "err", err)
	}

	srv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptor.Recovery(logger),
			interceptor.Logging(logger),
			interceptor.Auth(authCli),
		),
	)

	pb.RegisterFlightServiceServer(srv, handler.NewFlightHandler(svc))

	hs := health.NewServer()
	hs.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(srv, hs)
	reflection.Register(srv)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("flight-service listening", "port", port)
		if err := srv.Serve(lis); err != nil {
			logger.Error("grpc serve error", "err", err)
		}
	}()

	<-ctx.Done()
	logger.Info("shutdown signal received, gracefully stopping")
	srv.GracefulStop()
	logger.Info("flight-service stopped")
}
