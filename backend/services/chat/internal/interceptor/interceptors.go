package interceptor

import (
	"context"
	"log/slog"
	"runtime/debug"
	"strings"
	"time"

	authpb "github.com/travelohi/services/chat/internal/pb/auth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type ctxKey string

const (
	CtxUserIDKey ctxKey = "user_id"
	CtxRoleKey   ctxKey = "role"
	CtxEmailKey  ctxKey = "user_email"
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

func StreamLogging(logger *slog.Logger) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		start := time.Now()
		err := handler(srv, ss)
		logger.Info("grpc stream",
			"method", info.FullMethod,
			"duration_ms", time.Since(start).Milliseconds(),
			"code", status.Code(err).String(),
		)
		return err
	}
}

func StreamRecovery(logger *slog.Logger) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) (err error) {
		defer func() {
			if r := recover(); r != nil {
				logger.Error("panic recovered (stream)",
					"method", info.FullMethod,
					"panic", r,
					"stack", string(debug.Stack()),
				)
				err = status.Errorf(codes.Internal, "internal server error")
			}
		}()
		return handler(srv, ss)
	}
}

var publicMethods = map[string]struct{}{
	"/travelohi.chat.ChatService/Ping": {},
	"/grpc.health.v1.Health/Check":     {},
	"/grpc.health.v1.Health/Watch":     {},
	"/grpc.reflection.v1.ServerReflection/ServerReflectionInfo":      {},
	"/grpc.reflection.v1alpha.ServerReflection/ServerReflectionInfo": {},
}

func validate(ctx context.Context, authCli authpb.AuthServiceClient) (context.Context, error) {
	token := extractBearer(ctx)
	if token == "" {
		return nil, status.Error(codes.Unauthenticated, "missing bearer token")
	}
	if authCli == nil {
		return nil, status.Error(codes.Unavailable, "auth-service unreachable")
	}
	res, err := authCli.ValidateToken(ctx, &authpb.ValidateTokenRequest{AccessToken: token})
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "validate token failed")
	}
	if !res.GetValid() {
		return nil, status.Errorf(codes.Unauthenticated, "invalid token: %s", res.GetReason())
	}
	ctx = context.WithValue(ctx, CtxUserIDKey, res.GetUserId())
	ctx = context.WithValue(ctx, CtxRoleKey, res.GetRole())
	// Stash the raw bearer so chat-service can forward it to user-service
	// (e.g. LookupUsers for the admin conversation list).
	ctx = context.WithValue(ctx, CtxTokenKey, token)
	return ctx, nil
}

func UnaryAuth(authCli authpb.AuthServiceClient) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if _, ok := publicMethods[info.FullMethod]; ok {
			return handler(ctx, req)
		}
		newCtx, err := validate(ctx, authCli)
		if err != nil {
			return nil, err
		}
		return handler(newCtx, req)
	}
}

// authedStream wraps grpc.ServerStream to override Context() with the
// auth-enriched ctx. The underlying ServerStream's ctx is immutable.
type authedStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (a *authedStream) Context() context.Context { return a.ctx }

func StreamAuth(authCli authpb.AuthServiceClient) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		if _, ok := publicMethods[info.FullMethod]; ok {
			return handler(srv, ss)
		}
		newCtx, err := validate(ss.Context(), authCli)
		if err != nil {
			return err
		}
		return handler(srv, &authedStream{ServerStream: ss, ctx: newCtx})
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

func RoleFrom(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(CtxRoleKey).(string)
	return v, ok
}

func TokenFrom(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(CtxTokenKey).(string)
	return v, ok
}

// Forward attaches the caller's bearer to an outgoing gRPC call so the
// downstream service's AuthInterceptor and role check see the same JWT.
// Used when chat-service calls user-service.LookupUsers on the admin's behalf.
func Forward(ctx context.Context) context.Context {
	token, ok := TokenFrom(ctx)
	if !ok || token == "" {
		return ctx
	}
	return metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)
}
