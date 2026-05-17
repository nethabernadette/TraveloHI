package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/travelohi/backend/services/search/internal/cache"
	"github.com/travelohi/backend/services/search/internal/domain"
	"github.com/travelohi/backend/services/search/internal/handler"
	"github.com/travelohi/backend/services/search/internal/interceptor"
	authpb "github.com/travelohi/backend/services/search/internal/pb/auth"
	flightpb "github.com/travelohi/backend/services/search/internal/pb/flight"
	hotelpb "github.com/travelohi/backend/services/search/internal/pb/hotel"
	pb "github.com/travelohi/backend/services/search/internal/pb/search"
	"github.com/travelohi/backend/services/search/internal/repository"
	"github.com/travelohi/backend/services/search/internal/service"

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
	return env("POSTGRES_DB", "search_db")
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

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	port := env("GRPC_PORT", "9007")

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
	if err := db.AutoMigrate(&domain.SearchEvent{}); err != nil {
		logger.Error("auto-migrate failed", "err", err)
		os.Exit(1)
	}

	mcAddr := env("MEMCACHED_HOST", "memcached") + ":" + env("MEMCACHED_PORT", "11211")
	cc := cache.New(mcAddr)
	logger.Info("memcached configured", "addr", mcAddr)

	var authCli authpb.AuthServiceClient
	var flightCli flightpb.FlightServiceClient
	var hotelCli hotelpb.HotelServiceClient
	if conn := dialPeer(logger, "auth-service", env("AUTH_SERVICE_ADDR", "auth-service:9001")); conn != nil {
		authCli = authpb.NewAuthServiceClient(conn)
	}
	if conn := dialPeer(logger, "flight-service", env("FLIGHT_SERVICE_ADDR", "flight-service:9003")); conn != nil {
		flightCli = flightpb.NewFlightServiceClient(conn)
	}
	if conn := dialPeer(logger, "hotel-service", env("HOTEL_SERVICE_ADDR", "hotel-service:9004")); conn != nil {
		hotelCli = hotelpb.NewHotelServiceClient(conn)
	}

	repo := repository.NewSearchRepository(db)
	svc := service.NewSearchService(service.Dependencies{
		Repo: repo, Cache: cc,
		FlightCli: flightCli, HotelCli: hotelCli,
		Logger: logger,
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
			interceptor.OptionalAuth(authCli),
		),
	)

	pb.RegisterSearchServiceServer(srv, handler.NewSearchHandler(svc))

	health := health.NewServer()
	health.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(srv, health)
	reflection.Register(srv)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("search-service listening", "port", port)
		if err := srv.Serve(lis); err != nil {
			logger.Error("grpc serve error", "err", err)
		}
	}()

	<-ctx.Done()
	logger.Info("shutdown signal received, gracefully stopping")
	srv.GracefulStop()
	logger.Info("search-service stopped")
}
