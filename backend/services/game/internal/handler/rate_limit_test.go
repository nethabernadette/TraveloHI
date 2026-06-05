package handler

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/travelohi/services/game/internal/domain"
	"github.com/travelohi/services/game/internal/interceptor"
	commonpb "github.com/travelohi/services/game/internal/pb/common"
)

// fakePlayLog satisfies repository.PlayLogRepository for rate-limit testing.
// It just tallies in-memory rows and ignores ctx.
type fakePlayLog struct {
	rows []time.Time
}

func (f *fakePlayLog) Record(ctx context.Context, userID string) error {
	f.rows = append(f.rows, time.Now().UTC())
	return nil
}

func (f *fakePlayLog) CountSince(ctx context.Context, userID string, since time.Time) (int, error) {
	n := 0
	for _, t := range f.rows {
		if !t.Before(since) {
			n++
		}
	}
	return n, nil
}

type fakeMatches struct{}

func (fakeMatches) Create(ctx context.Context, m *domain.Match) error { return nil }
func (fakeMatches) Finish(ctx context.Context, id, winner, statusStr string, prize int64, endedAt time.Time) error {
	return nil
}

func ctxWithUser(uid string) context.Context {
	return context.WithValue(context.Background(), interceptor.CtxUserIDKey, uid)
}

func TestGetRateLimit_StartsAtZero(t *testing.T) {
	h := NewGameHandler(fakeMatches{}, &fakePlayLog{}, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	res, err := h.GetRateLimit(ctxWithUser("u1"), &commonpb.Empty{})
	if err != nil {
		t.Fatalf("GetRateLimit: %v", err)
	}
	if res.PlaysInWindow != 0 {
		t.Errorf("expected 0 plays, got %d", res.PlaysInWindow)
	}
	if res.Limit != int32(RateLimitMax) {
		t.Errorf("limit = %d, want %d", res.Limit, RateLimitMax)
	}
	if res.WindowSeconds != int64(RateLimitWindow/time.Second) {
		t.Errorf("window = %d, want %d", res.WindowSeconds, int64(RateLimitWindow/time.Second))
	}
}

func TestGetRateLimit_CountsRecentPlays(t *testing.T) {
	pl := &fakePlayLog{}
	h := NewGameHandler(fakeMatches{}, pl, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	// Record three recent plays and one outside the window.
	pl.rows = []time.Time{
		time.Now().Add(-1 * time.Minute),
		time.Now().Add(-3 * time.Minute),
		time.Now().Add(-9 * time.Minute),
		time.Now().Add(-15 * time.Minute), // outside the 10-minute window
	}
	res, err := h.GetRateLimit(ctxWithUser("u1"), &commonpb.Empty{})
	if err != nil {
		t.Fatal(err)
	}
	if res.PlaysInWindow != 3 {
		t.Errorf("expected 3 recent plays, got %d (entries=%d)", res.PlaysInWindow, len(pl.rows))
	}
}

func TestGetRateLimit_AnonymousRejected(t *testing.T) {
	h := NewGameHandler(fakeMatches{}, &fakePlayLog{}, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if _, err := h.GetRateLimit(context.Background(), &commonpb.Empty{}); err == nil {
		t.Error("expected Unauthenticated when no user context is present")
	}
}
