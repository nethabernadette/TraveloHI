package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/travelohi/backend/services/game/internal/arena"
	"github.com/travelohi/backend/services/game/internal/domain"
	"github.com/travelohi/backend/services/game/internal/handler"
	"github.com/travelohi/backend/services/game/internal/interceptor"
	authpb "github.com/travelohi/backend/services/game/internal/pb/auth"
	pb "github.com/travelohi/backend/services/game/internal/pb/game"
	walletpb "github.com/travelohi/backend/services/game/internal/pb/wallet"
	"github.com/travelohi/backend/services/game/internal/repository"
	"github.com/travelohi/backend/services/game/internal/wsserver"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/keepalive"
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
	return env("POSTGRES_DB", "game_db")
}

func dialPeer(logger *slog.Logger, name, addr string) *grpc.ClientConn {
	cc, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Warn("peer dial failed", "peer", name, "addr", addr, "err", err)
		return nil
	}
	logger.Info("peer client configured", "peer", name, "addr", addr)
	return cc
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	port := env("GRPC_PORT", "9009")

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
	if err := db.AutoMigrate(&domain.Match{}, &domain.PlayLog{}); err != nil {
		logger.Error("auto-migrate failed", "err", err)
		os.Exit(1)
	}

	if v := os.Getenv("GAME_PRIZE_AMOUNT"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n > 0 {
			arena.SetWinnerPrize(n)
		}
	}
	logger.Info("game prize configured", "amount", arena.WinnerPrize())

	var authCli authpb.AuthServiceClient
	var walletCli walletpb.WalletServiceClient
	if conn := dialPeer(logger, "auth-service", env("AUTH_SERVICE_ADDR", "auth-service:9001")); conn != nil {
		authCli = authpb.NewAuthServiceClient(conn)
	}
	if conn := dialPeer(logger, "wallet-service", env("WALLET_SERVICE_ADDR", "wallet-service:9006")); conn != nil {
		walletCli = walletpb.NewWalletServiceClient(conn)
	}

	matchRepo := repository.NewMatchRepository(db)
	playRepo := repository.NewPlayLogRepository(db)
	mm := arena.NewMatchmaker()

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		logger.Error("failed to listen", "err", err)
		os.Exit(1)
	}

	srv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptor.Recovery(logger),
			interceptor.Logging(logger),
			interceptor.UnaryAuth(authCli),
		),
		grpc.ChainStreamInterceptor(
			interceptor.StreamRecovery(logger),
			interceptor.StreamLogging(logger),
			interceptor.StreamAuth(authCli),
		),
		grpc.KeepaliveParams(keepalive.ServerParameters{
			Time:    30 * time.Second,
			Timeout: 10 * time.Second,
		}),
		grpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{
			MinTime:             10 * time.Second,
			PermitWithoutStream: true,
		}),
	)

	pb.RegisterGameServiceServer(srv, handler.NewGameHandler(matchRepo, playRepo, mm, walletCli, logger))

	hs := health.NewServer()
	hs.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(srv, hs)
	reflection.Register(srv)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("game-service listening", "port", port)
		if err := srv.Serve(lis); err != nil {
			logger.Error("grpc serve error", "err", err)
		}
	}()

	// WebSocket transport — see docs/websocket-migration.md.
	wsPort := env("WS_PORT", "9109")
	wsSrv := wsserver.New(wsserver.Deps{
		AuthClient:   authCli,
		WalletClient: walletCli,
		Matchmaker:   mm,
		Matches:      matchRepo,
		PlayLogs:     playRepo,
		Logger:       logger,
	})
	httpSrv := &http.Server{
		Addr:              ":" + wsPort,
		Handler:           wsSrv.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		logger.Info("game-service ws listening", "port", wsPort)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("ws serve error", "err", err)
		}
	}()

	<-ctx.Done()
	logger.Info("shutdown signal received, gracefully stopping")
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShutdown()
	_ = httpSrv.Shutdown(shutdownCtx)
	srv.GracefulStop()
	logger.Info("game-service stopped")
}
