package interceptor

import (
	"context"
	"errors"
	"testing"

	authpb "github.com/travelohi/services/admin/internal/pb/auth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// fakeAuth lets each test program the ValidateToken response. Only the one
// method we use is implemented; the rest panic if called.
type fakeAuth struct {
	authpb.AuthServiceClient
	res *authpb.ValidateTokenResponse
	err error
}

func (f *fakeAuth) ValidateToken(ctx context.Context, in *authpb.ValidateTokenRequest, _ ...grpc.CallOption) (*authpb.ValidateTokenResponse, error) {
	return f.res, f.err
}

func ctxWithBearer(token string) context.Context {
	md := metadata.New(map[string]string{"authorization": "Bearer " + token})
	return metadata.NewIncomingContext(context.Background(), md)
}

func runRoleGate(t *testing.T, ctx context.Context, fa *fakeAuth, method string) (any, error) {
	t.Helper()
	gate := RoleGate(fa)
	called := false
	resp, err := gate(ctx, "request", &grpc.UnaryServerInfo{FullMethod: method}, func(ctx context.Context, req any) (any, error) {
		called = true
		return "ok", nil
	})
	if called && err == nil && resp != "ok" {
		t.Fatalf("handler ran but returned unexpected response %v", resp)
	}
	return resp, err
}

func TestRoleGate_BlocksMissingBearer(t *testing.T) {
	_, err := runRoleGate(t, context.Background(), &fakeAuth{}, "/travelohi.admin.AdminService/ListUsers")
	if got := status.Code(err); got != codes.Unauthenticated {
		t.Errorf("expected Unauthenticated, got %v (%v)", got, err)
	}
}

func TestRoleGate_BlocksInvalidToken(t *testing.T) {
	fa := &fakeAuth{res: &authpb.ValidateTokenResponse{Valid: false, Reason: "expired"}}
	_, err := runRoleGate(t, ctxWithBearer("bad"), fa, "/travelohi.admin.AdminService/ListUsers")
	if got := status.Code(err); got != codes.Unauthenticated {
		t.Errorf("expected Unauthenticated for invalid token, got %v", got)
	}
}

func TestRoleGate_BlocksNonAdmin(t *testing.T) {
	fa := &fakeAuth{res: &authpb.ValidateTokenResponse{Valid: true, UserId: "u1", Role: "user"}}
	_, err := runRoleGate(t, ctxWithBearer("ok"), fa, "/travelohi.admin.AdminService/ListUsers")
	if got := status.Code(err); got != codes.PermissionDenied {
		t.Errorf("expected PermissionDenied for user role, got %v (%v)", got, err)
	}
}

func TestRoleGate_AllowsAdmin(t *testing.T) {
	fa := &fakeAuth{res: &authpb.ValidateTokenResponse{Valid: true, UserId: "admin-1", Role: "admin"}}
	resp, err := runRoleGate(t, ctxWithBearer("ok"), fa, "/travelohi.admin.AdminService/ListUsers")
	if err != nil {
		t.Fatalf("admin should pass, got error: %v", err)
	}
	if resp != "ok" {
		t.Errorf("handler should run for admin, got %v", resp)
	}
}

func TestRoleGate_BypassesPublicPing(t *testing.T) {
	// No fake auth needed — Ping is in the public allowlist.
	gate := RoleGate(nil)
	called := false
	_, err := gate(context.Background(), "request", &grpc.UnaryServerInfo{FullMethod: "/travelohi.admin.AdminService/Ping"}, func(ctx context.Context, req any) (any, error) {
		called = true
		return "pong", nil
	})
	if err != nil {
		t.Errorf("Ping should pass through, got %v", err)
	}
	if !called {
		t.Error("handler did not run for public Ping")
	}
}

func TestRoleGate_ReturnsUnavailableWhenAuthClientNil(t *testing.T) {
	gate := RoleGate(nil)
	_, err := gate(ctxWithBearer("x"), "request", &grpc.UnaryServerInfo{FullMethod: "/travelohi.admin.AdminService/ListUsers"}, func(ctx context.Context, req any) (any, error) {
		return nil, nil
	})
	if got := status.Code(err); got != codes.Unavailable {
		t.Errorf("nil authCli should yield Unavailable, got %v", got)
	}
}

func TestRoleGate_PropagatesAuthClientError(t *testing.T) {
	fa := &fakeAuth{err: errors.New("network down")}
	_, err := runRoleGate(t, ctxWithBearer("x"), fa, "/travelohi.admin.AdminService/ListUsers")
	if got := status.Code(err); got != codes.Unauthenticated {
		t.Errorf("auth client error should map to Unauthenticated, got %v", got)
	}
}

func TestExtractBearer_LowercasePrefix(t *testing.T) {
	md := metadata.New(map[string]string{"authorization": "bearer abc"})
	ctx := metadata.NewIncomingContext(context.Background(), md)
	if got := extractBearer(ctx); got != "abc" {
		t.Errorf("expected 'abc', got %q", got)
	}
}

func TestExtractBearer_RawToken(t *testing.T) {
	md := metadata.New(map[string]string{"authorization": "raw-token"})
	ctx := metadata.NewIncomingContext(context.Background(), md)
	if got := extractBearer(ctx); got != "raw-token" {
		t.Errorf("expected 'raw-token' passthrough, got %q", got)
	}
}
