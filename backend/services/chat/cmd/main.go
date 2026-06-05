package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/travelohi/services/chat/internal/cache"
	"github.com/travelohi/services/chat/internal/domain"
	"github.com/travelohi/services/chat/internal/handler"
	"github.com/travelohi/services/chat/internal/hub"
	"github.com/travelohi/services/chat/internal/interceptor"
	authpb "github.com/travelohi/services/chat/internal/pb/auth"
	pb "github.com/travelohi/services/chat/internal/pb/chat"
	userpb "github.com/travelohi/services/chat/internal/pb/user"
	"github.com/travelohi/services/chat/internal/repository"
	"github.com/travelohi/services/chat/internal/wsserver"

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
	return env("POSTGRES_DB", "chat_db")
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

	port := env("GRPC_PORT", "9008")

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
	if err := db.AutoMigrate(&domain.Conversation{}, &domain.Message{}); err != nil {
		logger.Error("auto-migrate failed", "err", err)
		os.Exit(1)
	}

	var authCli authpb.AuthServiceClient
	if conn := dialPeer(logger, "auth-service", env("AUTH_SERVICE_ADDR", "auth-service:9001")); conn != nil {
		authCli = authpb.NewAuthServiceClient(conn)
	}
	// user-service client — chat-service uses it to enrich the admin's
	// conversation list with the user's real identity (name + avatar).
	// Optional; if the dial fails we fall back to email-only display.
	var userCli userpb.UserServiceClient
	if conn := dialPeer(logger, "user-service", env("USER_SERVICE_ADDR", "user-service:9002")); conn != nil {
		userCli = userpb.NewUserServiceClient(conn)
	}

	convRepo := repository.NewConversationRepository(db)
	msgRepo := repository.NewMessageRepository(db)
	h := hub.New()

	mc := cache.New(env("MEMCACHED_ADDR", "memcached:11211"))
	if mc != nil {
		logger.Info("memcached configured", "addr", env("MEMCACHED_ADDR", "memcached:11211"))
	}

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		logger.Error("failed to listen", "err", err)
		os.Exit(1)
	}

	// Long-lived streams need keepalive tuned so idle minutes don't cull the connection.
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

	pb.RegisterChatServiceServer(srv, handler.NewChatHandler(convRepo, msgRepo, h, mc, userCli, logger))

	hs := health.NewServer()
	hs.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(srv, hs)
	reflection.Register(srv)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("chat-service listening", "port", port)
		if err := srv.Serve(lis); err != nil {
			logger.Error("grpc serve error", "err", err)
		}
	}()

	// WebSocket transport — see docs/websocket-migration.md. The browser
	// can't speak gRPC bidi, so the SPA connects here instead. The handler
	// shares the same hub + repos as the gRPC handler so a browser user and
	// a grpcurl admin can chat with each other.
	wsPort := env("WS_PORT", "9108")
	wsSrv := wsserver.New(wsserver.Deps{
		AuthClient:    authCli,
		Conversations: convRepo,
		Messages:      msgRepo,
		Hub:           h,
		Cache:         mc,
		Logger:        logger,
	})
	httpSrv := &http.Server{
		Addr:              ":" + wsPort,
		Handler:           wsSrv.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		logger.Info("chat-service ws listening", "port", wsPort)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("ws serve error", "err", err)
		}
	}()

	<-ctx.Done()
	logger.Info("shutdown signal received, gracefully stopping")
	// Stop the WS listener first so we don't strand a browser mid-frame
	// while the gRPC server is still draining.
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShutdown()
	_ = httpSrv.Shutdown(shutdownCtx)
	srv.GracefulStop()
	logger.Info("chat-service stopped")
}
