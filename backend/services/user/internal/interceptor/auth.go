package interceptor

import (
	"context"
	"strings"

	// "github.com/travelohi/backend/services/auth/internal/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type ctxKey string

const (
	CtxUserIDKey ctxKey = "user_id"
	CtxRoleKey   ctxKey = "role"
)

var publicMethods = map[string]struct{}{
	"/travelohi.auth.AuthService/Ping":                   {},
	"/travelohi.auth.AuthService/Register":               {},
	"/travelohi.auth.AuthService/Login":                  {},
	"/travelohi.auth.AuthService/ValidateToken":          {},
	"/travelohi.auth.AuthService/RefreshToken":           {},
	"/travelohi.auth.AuthService/RequestOTP":             {},
	"/travelohi.auth.AuthService/VerifyOTP":              {},
	"/travelohi.auth.AuthService/LoginWithOTP":           {},
	"/travelohi.auth.AuthService/ListSecurityQuestions":  {},
	"/travelohi.auth.AuthService/LookupSecurityQuestion": {},
	"/travelohi.auth.AuthService/ResetPassword":          {},
	"/grpc.health.v1.Health/Check":                       {},
	"/grpc.health.v1.Health/Watch":                       {},
	"/grpc.reflection.v1.ServerReflection/ServerReflectionInfo":       {},
	"/grpc.reflection.v1alpha.ServerReflection/ServerReflectionInfo":  {},
}

var adminMethods = map[string]struct{}{
	"/travelohi.auth.AuthService/ListUsers": {},
	"/travelohi.auth.AuthService/BanUser":   {},
	"/travelohi.auth.AuthService/UnbanUser": {},
	"/travelohi.auth.AuthService/SetRole":   {},
}

func Auth(svc service.AuthService) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if _, ok := publicMethods[info.FullMethod]; ok {
			return handler(ctx, req)
		}
		token := extractBearer(ctx)
		if token == "" {
			return nil, status.Error(codes.Unauthenticated, "missing bearer token")
		}
		res := svc.ValidateToken(ctx, token)
		if !res.Valid {
			return nil, status.Errorf(codes.Unauthenticated, "invalid token: %s", res.Reason)
		}
		if _, adminOnly := adminMethods[info.FullMethod]; adminOnly && res.Role != "admin" {
			return nil, status.Error(codes.PermissionDenied, "admin role required")
		}
		ctx = context.WithValue(ctx, CtxUserIDKey, res.UserID)
		ctx = context.WithValue(ctx, CtxRoleKey, res.Role)
		return handler(ctx, req)
	}
}

func extractBearer(ctx context.Context) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ""
	}
	vals := md.Get("authorization")
	if len(vals) == 0 {
		return ""
	}
	val := vals[0]
	if strings.HasPrefix(strings.ToLower(val), "bearer ") {
		return strings.TrimSpace(val[7:])
	}
	return val
}

func UserIDFrom(ctx context.Context) (string, bool) {
	val, ok := ctx.Value(CtxUserIDKey).(string)
	return val, ok
}

func RoleFrom(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(CtxRoleKey).(string)
	return v, ok
}