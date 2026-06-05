package interceptor

import (
	"context"
	"log/slog"
	"runtime/debug"
	"strings"
	"time"

	authpb "github.com/travelohi/services/search/internal/pb/auth"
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
			if r := recover(); r != nil {
				logger.Error("panic recovered",
					"method", info.FullMethod,
					"panic", r,
					"stack", string(debug.Stack()),
				)
				err = status.Errorf(codes.Internal, "internal server error")
			}
		}()
		return handler(ctx, req)
	}
}

// authedMethods strictly requires a JWT (rejects unauth callers).
// requiredMethods are the *only* RPCs that need auth; everything else allows
// anonymous traffic and just enriches ctx if a valid token happens to be present.
var requiredMethods = map[string]struct{}{
	"/travelohi.search.SearchService/GetUserHistory": {},
}

// OptionalAuth validates tokens when present, rejects when missing on
// "requiredMethods", and lets anonymous calls through otherwise. This is the
// "anon-OK browsing + per-user history" pattern from the plan.
func OptionalAuth(authCli authpb.AuthServiceClient) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		token := extractBearer(ctx)
		if token == "" {
			if _, required := requiredMethods[info.FullMethod]; required {
				return nil, status.Error(codes.Unauthenticated, "missing bearer token")
			}
			return handler(ctx, req)
		}
		if authCli == nil {
			if _, required := requiredMethods[info.FullMethod]; required {
				return nil, status.Error(codes.Unavailable, "auth-service unreachable")
			}
			return handler(ctx, req)
		}
		res, err := authCli.ValidateToken(ctx, &authpb.ValidateTokenRequest{AccessToken: token})
		if err != nil || !res.GetValid() {
			if _, required := requiredMethods[info.FullMethod]; required {
				return nil, status.Errorf(codes.Unauthenticated, "invalid token")
			}
			return handler(ctx, req)
		}
		ctx = context.WithValue(ctx, CtxUserIDKey, res.GetUserId())
		ctx = context.WithValue(ctx, CtxRoleKey, res.GetRole())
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
