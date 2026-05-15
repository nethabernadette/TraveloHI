package main

import (
	"context"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/travelohi/backend/services/email/internal/handler"
	"github.com/travelohi/backend/services/email/internal/interceptor"
	pb "github.com/travelohi/backend/services/email/internal/pb/email"
	"github.com/travelohi/backend/services/email/internal/service"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

func env(key, def string) string {
	if env := os.Getenv(key); env != "" {
		return env
	}
	return def
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	port := env("GRPC_PORT", "9010")

	config := service.SMTPConfig{
		Host: env("SMTP_HOST", "smtp.gmail.com"),
		Port: env("SMTP_PORT", "587"),
		From: env("SMTP_FROM", "no-reply@travelohi.com"),
		User: os.Getenv("SMTP_USER"),
		Password: os.Getenv("SMTP_PASSWORD"),
	}

	templatesDir := env("EMAIL_TEMPLATES_DIR", "./templates")
	absTemplatesDir, err := filepath.Abs(templatesDir)
	if err != nil {
		logger.Error("failed to resolve templates dir", "dir", templatesDir, "err", err)
		os.Exit(1)
	}

	if config.User == "" || config.Password == "" {
		logger.Error("SMTP_USER and SMTP_PASSWORD must both be set (Gmail App Password)")
		os.Exit(1)
	}

	logger.Info("smtp configuration loaded",
		"host", config.Host,
		"port", config.Port,
		"from", config.From,
		"templates_dir", absTemplatesDir,
	)

	emailSvc, err := service.NewEmailService(logger, absTemplatesDir, config)
	if err != nil {
		logger.Error("failed to initialize email service", "err", err)
		os.Exit(1)
	}

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		logger.Error("failed to listen", "port", port, "err", err)
		os.Exit(1)
	}

	server := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptor.Recovery(logger),
			interceptor.Logging(logger),
		),
	)

	pb.RegisterEmailServiceServer(server, handler.NewEmailHandler(emailSvc))

	health := health.NewServer()
	health.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(server, health)

	reflection.Register(server)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("email-service listening", "port", port)
		if err := server.Serve(lis); err != nil {
			logger.Error("grpc serve error", "err", err)
		}
	}()
	
	<-ctx.Done()
	logger.Info("shutdown signal received, gracefully stopping")
	server.GracefulStop()
	logger.Info("email-service stopped")
}