package handler

import (
	"context"
	"errors"

	"github.com/travelohi/backend/services/auth/internal/interceptor"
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

func (handler *AuthHandler) Logout(ctx context.Context, _ *commonpb.Empty) (*commonpb.Empty, error) {
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	if err := handler.svc.Logout(ctx, uid); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &commonpb.Empty{}, nil
}

func (handler *AuthHandler) ValidateToken(ctx context.Context, req *authpb.ValidateTokenRequest) (*authpb.ValidateTokenResponse, error) {
	result := handler.svc.ValidateToken(ctx, req.GetAccessToken())
	return &authpb.ValidateTokenResponse{
		Valid:  result.Valid,
		UserId: result.UserID,
		Role:   result.Role,
		Jti:    result.JTI,
		Reason: result.Reason,
	}, nil
}

func (handler *AuthHandler) RefreshToken(ctx context.Context, req *authpb.RefreshTokenRequest) (*authpb.LoginResponse, error) {
	res, err := handler.svc.RefreshToken(ctx, req.GetRefreshToken())
	if err != nil {
		return nil, toStatus(err)
	}
	return loginResponse(res), nil
}

func (handler *AuthHandler) RequestOTP(ctx context.Context, req *authpb.RequestOTPRequest) (*authpb.RequestOTPResponse, error) {
	purpose := purposeToString(req.GetPurpose())
	res, err := handler.svc.RequestOTP(ctx, req.GetEmail(), purpose)
	if err != nil {
		return nil, toStatus(err)
	}
	return &authpb.RequestOTPResponse{Sent: res.Sent, ExpiresAt: res.ExpiresAt}, nil
}

func (handler *AuthHandler) VerifyOTP(ctx context.Context, req *authpb.VerifyOTPRequest) (*authpb.VerifyOTPResponse, error) {
	res, err := handler.svc.VerifyOTP(ctx, service.VerifyOTPInput{
		Email:   req.GetEmail(),
		Code:    req.GetCode(),
		Purpose: purposeToString(req.GetPurpose()),
	})
	if err != nil {
		return nil, toStatus(err)
	}
	return &authpb.VerifyOTPResponse{Verified: res.Verified, ResetToken: res.ResetToken}, nil
}

func (handler *AuthHandler) LoginWithOTP(ctx context.Context, req *authpb.LoginWithOTPRequest) (*authpb.LoginResponse, error) {
	res, err := handler.svc.LoginWithOTP(ctx, service.LoginWithOTPInput{
		Email:          req.GetEmail(),
		Code:           req.GetCode(),
		RecaptchaToken: req.GetRecaptchaToken(),
	})
	if err != nil {
		return nil, toStatus(err)
	}
	return loginResponse(res), nil
}

func (handler *AuthHandler) ListSecurityQuestions(ctx context.Context, _ *commonpb.Empty) (*authpb.ListSecurityQuestionsResponse, error) {
	qs, err := handler.svc.ListSecurityQuestions(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := &authpb.ListSecurityQuestionsResponse{}
	for _, q := range qs {
		out.Questions = append(out.Questions, &authpb.SecurityQuestion{Id: int32(q.ID), Text: q.Text})
	}
	return out, nil
}

func (handler *AuthHandler) LookupSecurityQuestion(ctx context.Context, req *authpb.LookupSecurityQuestionRequest) (*authpb.LookupSecurityQuestionResponse, error) {
	res, err := handler.svc.LookupSecurityQuestion(ctx, req.GetEmail())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &authpb.LookupSecurityQuestionResponse{
		Found:        res.Found,
		QuestionId:   res.QuestionID,
		QuestionText: res.QuestionText,
	}, nil
}

func (handler *AuthHandler) ListUsers(ctx context.Context, req *authpb.ListUsersRequest) (*authpb.ListUsersResponse, error) {
	users, total, err := handler.svc.ListUsers(ctx, req.GetEmailContains(), int(req.GetPage()), int(req.GetPageSize()))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	page := req.GetPage()
	pageSize := req.GetPageSize()
	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = 50
	}
	out := &authpb.ListUsersResponse{Page: page, PageSize: pageSize, Total: int32(total)}
	for i := range users {
		user := &users[i]
		out.Users = append(out.Users, &authpb.AdminUserView{
			UserId:    user.ID,
			Email:     user.Email,
			Role:      user.Role,
			IsBanned:  user.IsBanned,
			CreatedAt: user.CreatedAt.Unix(),
		})
	}
	return out, nil
}

func (handler *AuthHandler) BanUser(ctx context.Context, req *authpb.BanUserRequest) (*commonpb.Empty, error) {
	if err := handler.svc.BanUser(ctx, req.GetUserId(), req.GetReason()); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &commonpb.Empty{}, nil
}

func (handler *AuthHandler) UnbanUser(ctx context.Context, req *authpb.UnbanUserRequest) (*commonpb.Empty, error) {
	if err := handler.svc.UnbanUser(ctx, req.GetUserId()); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &commonpb.Empty{}, nil
}

func (handler *AuthHandler) SetRole(ctx context.Context, req *authpb.SetRoleRequest) (*commonpb.Empty, error) {
	if err := handler.svc.SetRole(ctx, req.GetUserId(), req.GetRole()); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &commonpb.Empty{}, nil
}

func (handler *AuthHandler) ResetPassword(ctx context.Context, req *authpb.ResetPasswordRequest) (*authpb.ResetPasswordResponse, error) {
	if err := handler.svc.ResetPassword(ctx, service.ResetPasswordInput{
		Email:          req.GetEmail(),
		ResetToken:     req.GetResetToken(),
		SecurityAnswer: req.GetSecurityAnswer(),
		NewPassword:    req.GetNewPassword(),
	}); err != nil {
		return nil, toStatus(err)
	}
	return &authpb.ResetPasswordResponse{Changed: true}, nil
}

func loginResponse(res *service.LoginResult) *authpb.LoginResponse {
	return &authpb.LoginResponse{
		AccessToken:      res.AccessToken,
		RefreshToken:     res.RefreshToken,
		UserId:           res.UserID,
		Role:             res.Role,
		ExpiresAt:        res.ExpiresAt,
		RefreshExpiresAt: res.RefreshExpiresAt,
	}
}

func purposeToString(purpose authpb.OTPPurpose) string {
	switch purpose {
	case authpb.OTPPurpose_OTP_PURPOSE_ACTIVATION:
		return service.OTPPurposeActivation
	case authpb.OTPPurpose_OTP_PURPOSE_LOGIN:
		return service.OTPPurposeLogin
	default:
		return service.OTPPurposePasswordReset
	}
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