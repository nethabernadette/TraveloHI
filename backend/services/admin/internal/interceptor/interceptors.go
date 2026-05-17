package interceptor

import (
	"context"
	"log/slog"
	"runtime/debug"
	"strings"
	"time"

	authpb "github.com/travelohi/backend/services/admin/internal/pb/auth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type ctxKey string

const (
	CtxUserIDKey ctxKey = "user_id"
	CtxRoleKey   ctxKey = "role"
	CtxTokenKey  ctxKey = "bearer_token"
)

func Logging(logger *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		logger.Info("grpc call",
			"method", info.FullMethod,
			"duration_ms", time.Since(start).Milliseconds(),
			"code", status.Code(err).String(),
		)
		return resp, err
	}
}

func Recovery(logger *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		defer func() {
			if recovered := recover(); recovered != nil {
				logger.Error("panic recovered",
					"method", info.FullMethod,
					"panic", recovered,
					"stack", string(debug.Stack()),
				)
				err = status.Errorf(codes.Internal, "internal server error")
			}
		}()
		return handler(ctx, req)
	}
}

var publicMethods = map[string]struct{}{
	"/travelohi.admin.AdminService/Ping":                              {},
	"/grpc.health.v1.Health/Check":                                    {},
	"/grpc.health.v1.Health/Watch":                                    {},
	"/grpc.reflection.v1.ServerReflection/ServerReflectionInfo":       {},
	"/grpc.reflection.v1alpha.ServerReflection/ServerReflectionInfo":  {},
}

func RoleGate(authCli authpb.AuthServiceClient) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if _, ok := publicMethods[info.FullMethod]; ok {
			return handler(ctx, req)
		}
		if authCli == nil {
			return nil, status.Error(codes.Unavailable, "auth-service unreachable")
		}
		token := extractBearer(ctx)
		if token == "" {
			return nil, status.Error(codes.Unauthenticated, "missing bearer token")
		}
		res, err := authCli.ValidateToken(ctx, &authpb.ValidateTokenRequest{AccessToken: token})
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, "validate token failed")
		}
		if !res.GetValid() {
			return nil, status.Errorf(codes.Unauthenticated, "invalid token: %s", res.GetReason())
		}
		if res.GetRole() != "admin" {
			return nil, status.Error(codes.PermissionDenied, "admin role required")
		}
		ctx = context.WithValue(ctx, CtxUserIDKey, res.GetUserId())
		ctx = context.WithValue(ctx, CtxRoleKey, res.GetRole())
		ctx = context.WithValue(ctx, CtxTokenKey, token)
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
	val, ok := ctx.Value(CtxUserIDKey).(string)
	return val, ok
}

func TokenFrom(ctx context.Context) (string, bool) {
	val, ok := ctx.Value(CtxTokenKey).(string)
	return val, ok
}

func Forward(ctx context.Context) context.Context {
	token, ok := TokenFrom(ctx)
	if !ok || token == "" {
		return ctx
	}
	return metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)
}
