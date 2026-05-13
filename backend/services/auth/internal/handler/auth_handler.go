package handler

import (
	"context"

	authpb "github.com/travelohi/backend/services/auth/internal/pb/auth"
	commonpb "github.com/travelohi/backend/services/auth/internal/pb/common"
	"github.com/travelohi/backend/services/auth/internal/service"
)

type AuthHandler struct {
	authpb.UnimplementedAuthServiceServer
	svc service.AuthService
}

func NewAuthHandler(svc service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

func (handler *AuthHandler) Ping(ctx context.Context, _ *commonpb.Empty) (*authpb.PingResponse, error) {
	return &authpb.PingResponse{Message: "pong from auth-service"}, nil
}
