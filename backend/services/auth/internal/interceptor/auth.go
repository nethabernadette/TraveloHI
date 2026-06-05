package interceptor

import (
	"context"
	"strings"

	"github.com/travelohi/services/auth/internal/service"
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

// publicMethods is the allowlist of RPCs callable without a JWT.
// Anything not listed must arrive with a valid Bearer token; the interceptor
// validates the token (signature + JTI freshness) via the local service.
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

// adminMethods require the validated JWT to carry role == "admin".
// Defense in depth on top of the admin-service's own role check.
var adminMethods = map[string]struct{}{
	"/travelohi.auth.AuthService/ListUsers": {},
	"/travelohi.auth.AuthService/BanUser":   {},
	"/travelohi.auth.AuthService/UnbanUser": {},
	"/travelohi.auth.AuthService/SetRole":   {},
}

// Auth returns a unary interceptor that injects user_id + role into ctx when
// the request carries a valid Bearer token, and rejects calls to protected
// methods that don't. Methods listed in adminMethods additionally require
// role=="admin".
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
	v := vals[0]
	if strings.HasPrefix(strings.ToLower(v), "bearer ") {
		return strings.TrimSpace(v[7:])
	}
	return v
}

func UserIDFrom(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(CtxUserIDKey).(string)
	return v, ok
}
