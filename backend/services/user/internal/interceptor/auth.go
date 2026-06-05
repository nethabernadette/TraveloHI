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

// publicMethods lists RPCs that bypass JWT validation.
//   - Ping: liveness check.
//   - CreateProfile: called server-to-server by auth-service during Register;
//     production would gate this with mTLS or a service token, but for the
//     test we leave it open so registration completes without the not-yet-
//     issued JWT.
var publicMethods = map[string]struct{}{
	"/travelohi.user.UserService/Ping":          {},
	"/travelohi.user.UserService/CreateProfile": {},
	// GetPublicProfiles enriches publicly-visible content (hotel reviews) with
	// reviewer name + avatar. Reviews are viewable by guests, so the calling
	// hotel-service may have no bearer to forward; the data returned is already
	// public display data only. Same server-to-server rationale as CreateProfile.
	"/travelohi.user.UserService/GetPublicProfiles": {},
	"/grpc.health.v1.Health/Check":              {},
	"/grpc.health.v1.Health/Watch":              {},
	"/grpc.reflection.v1.ServerReflection/ServerReflectionInfo":      {},
	"/grpc.reflection.v1alpha.ServerReflection/ServerReflectionInfo": {},
}

// Auth returns a unary interceptor that delegates JWT validation to the
// auth-service. On success it injects user_id + role into ctx; on failure it
// returns Unauthenticated so handlers cannot accidentally serve unauth'd data.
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

// RoleFrom returns the JWT-asserted role injected by the AuthInterceptor.
// Used by admin-gated RPCs (e.g. LookupUsers) for the in-handler role check.
func RoleFrom(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(CtxRoleKey).(string)
	return v, ok
}
