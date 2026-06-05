package interceptor

import (
	"context"
	"strings"

	authpb "github.com/travelohi/services/user/internal/pb/auth"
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
	"/travelohi.user.UserService/Ping":          {},
	"/travelohi.user.UserService/CreateProfile": {},


	"/travelohi.user.UserService/GetPublicProfiles": {},
	"/grpc.health.v1.Health/Check":              {},
	"/grpc.health.v1.Health/Watch":              {},
	"/grpc.reflection.v1.ServerReflection/ServerReflectionInfo":      {},
	"/grpc.reflection.v1alpha.ServerReflection/ServerReflectionInfo": {},
}


func Auth(authCli authpb.AuthServiceClient) grpc.UnaryServerInterceptor {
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


func RoleFrom(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(CtxRoleKey).(string)
	return v, ok
}
