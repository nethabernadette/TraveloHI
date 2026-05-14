package handler

import (
	"context"
	"errors"

	authpb "github.com/travelohi/backend/services/auth/internal/pb/auth"
	commonpb "github.com/travelohi/backend/services/auth/internal/pb/common"
	"github.com/travelohi/backend/services/auth/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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

func (handler *AuthHandler) Register(ctx context.Context, req *authpb.RegisterRequest) (*authpb.RegisterResponse, error) {
	result, err := handler.svc.Register(ctx, service.RegisterInput{
		Email : req.GetEmail(),
		Password:               req.GetPassword(),
		FirstName:              req.GetFirstName(),
		LastName:               req.GetLastName(),
		DOB:                    req.GetDob(),
		Gender:                 req.GetGender(),
		SubscribeNewsletter:    req.GetSubscribeNewsletter(),
		SecurityQuestionID:     req.GetSecurityQuestionId(),
		SecurityQuestionAnswer: req.GetSecurityQuestionAnswer(),
		RecaptchaToken:         req.GetRecaptchaToken(),
		AvatarDataURL:          req.GetAvatarDataUrl(),
	})

	if err != nil {
		return nil, toStatus(err)
	}
	return &authpb.RegisterResponse{
		UserId: result.UserID,
		Email: result.Email,
	}, nil
}

func (handler *AuthHandler) Login(ctx context.Context, req *authpb.LoginRequest) (*authpb.LoginResponse, error) {
	res, err := handler.svc.Login(ctx, service.LoginInput{
		Email: req.GetEmail(),
		Password: req.GetPassword(),
		RecaptchaToken: req.GetRecaptchaToken(),
	})
	if err != nil {
		return nil, toStatus(err)
	}
	return loginResponse(res), nil
}

func toStatus(err error) error {
	switch {
	case errors.Is(err, service.ErrInvalidEmail):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, service.ErrWeakPassword),
		errors.Is(err, service.ErrSamePassword),
		errors.Is(err, service.ErrInvalidName),
		errors.Is(err, service.ErrInvalidDOB),
		errors.Is(err, service.ErrUnderage):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, service.ErrEmailBanned):
		return status.Error(codes.PermissionDenied, err.Error())
	case errors.Is(err, service.ErrUserAlreadyExists):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, service.ErrUserNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, service.ErrUserBanned):
		return status.Error(codes.PermissionDenied, err.Error())
	case errors.Is(err, service.ErrUserNotActivated):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, service.ErrInvalidCredentials),
		errors.Is(err, service.ErrInvalidToken):
		return status.Error(codes.Unauthenticated, err.Error())
	case errors.Is(err, service.ErrInvalidSecQuestion),
		errors.Is(err, service.ErrInvalidSecAnswer),
		errors.Is(err, service.ErrInvalidOTP),
		errors.Is(err, service.ErrInvalidResetToken):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, service.ErrRateLimited):
		return status.Error(codes.ResourceExhausted, err.Error())
	case errors.Is(err, service.ErrRecaptchaFailed):
		return status.Error(codes.PermissionDenied, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}

func loginResponse(res *service.LoginResult) *authpb.LoginResponse {
	return &authpb.LoginResponse{
		AccessToken: res.AccessToken,
		RefreshToken: res.RefreshToken,
		UserId: res.UserID,
		Role: res.Role,
		ExpiresAt: res.ExpiresAt,
		RefreshExpiresAt: res.RefreshExpiresAt,
	}
}