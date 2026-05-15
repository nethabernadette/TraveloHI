package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/travelohi/backend/services/user/internal/cache"
	"github.com/travelohi/backend/services/user/internal/domain"
	"github.com/travelohi/backend/services/user/internal/handler"
	"github.com/travelohi/backend/services/user/internal/interceptor"
	authpb "github.com/travelohi/backend/services/user/internal/pb/auth"
	pb "github.com/travelohi/backend/services/user/internal/pb/user"
	"github.com/travelohi/backend/services/user/internal/repository"
	"github.com/travelohi/backend/services/user/internal/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func dbName() string {
	if env := os.Getenv("DB_NAME"); env != "" {
		return env
	}
	return getenv("POSTGRES_DB", "user_db")
}

func openDB() (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		getenv("POSTGRES_HOST", "postgres"),
		getenv("POSTGRES_PORT", "5432"),
		getenv("POSTGRES_USER", "travelohi"),
		getenv("POSTGRES_PASSWORD", "travelohi"),
		dbName(),
	)
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}

func dialAuth(logger *slog.Logger) authpb.AuthServiceClient {
	addr := getenv("AUTH_SERVICE_ADDR", "auth-service:9001")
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

	port := getenv("GRPC_PORT", "9002")

	db, err := openDB()
	if err != nil {
		logger.Error("postgres connection failed", "err", err)
		os.Exit(1)
	}
	logger.Info("postgres connected", "db", dbName())

	if err := db.Exec("CREATE EXTENSION IF NOT EXISTS citext").Error; err != nil {
		logger.Warn("create extension citext failed", "err", err)
	}
	if err := db.Exec("CREATE EXTENSION IF NOT EXISTS pgcrypto").Error; err != nil {
		logger.Warn("create extension pgcrypto failed", "err", err)
	}
	if err := db.AutoMigrate(&domain.Profile{}, &domain.PaymentMethod{}, &domain.BankAccount{}); err != nil {
		logger.Error("auto-migrate failed", "err", err)
		os.Exit(1)
	}
	
	if err := db.Exec("ALTER TABLE profiles DROP COLUMN IF EXISTS avatar_url").Error; err != nil {
		logger.Warn("drop legacy profiles.avatar_url failed", "err", err)
	}

	mcAddr := getenv("MEMCACHED_HOST", "memcached") + ":" + getenv("MEMCACHED_PORT", "11211")
	cc := cache.New(mcAddr)
	logger.Info("memcached configured", "addr", mcAddr)

	profileRepo := repository.NewProfileRepository(db)
	methodRepo := repository.NewPaymentMethodRepository(db)
	bankRepo := repository.NewBankAccountRepository(db)
	svc := service.NewUserService(service.Deps{
		Profiles: profileRepo,
		Methods:  methodRepo,
		Banks:    bankRepo,
		Cache:    cc,
		Logger:   logger,
	})

	authCli := dialAuth(logger)

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		logger.Error("failed to listen", "err", err)
		os.Exit(1)
	}

	server := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptor.Recovery(logger),
			interceptor.Logging(logger),
			interceptor.Auth(authCli),
		),
	)

	pb.RegisterUserServiceServer(server, handler.NewUserHandler(svc))

	health := health.NewServer()
	health.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(server, health)
	reflection.Register(server)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("user-service gRPC listening", "port", port)
		if err := server.Serve(lis); err != nil {
			logger.Error("grpc serve error", "err", err)
		}
	}()

	<-ctx.Done()
	logger.Info("shutdown signal received, gracefully stopping")
	server.GracefulStop()
	logger.Info("user-service stopped")
}
