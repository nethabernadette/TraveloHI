package service

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/travelohi/services/search/internal/cache"
	"github.com/travelohi/services/search/internal/domain"
	"github.com/travelohi/services/search/internal/repository"
)

type fakeRepo struct {
	events  []domain.SearchEvent
	popular []repository.PopularTerm
}

func (f *fakeRepo) Insert(ctx context.Context, e *domain.SearchEvent) error {
	f.events = append(f.events, *e)
	return nil
}
func (f *fakeRepo) Popular(ctx context.Context, limit int) ([]repository.PopularTerm, error) {
	if limit < len(f.popular) {
		return f.popular[:limit], nil
	}
	return f.popular, nil
}
func (f *fakeRepo) UserHistory(ctx context.Context, userID string, limit int) ([]domain.SearchEvent, error) {
	var out []domain.SearchEvent
	for _, e := range f.events {
		if e.UserID == userID {
			out = append(out, e)
		}
	}
	if limit > 0 && limit < len(out) {
		out = out[:limit]
	}
	return out, nil
}

func newSvc(t *testing.T) (*searchService, *fakeRepo) {
	t.Helper()
	repo := &fakeRepo{}
	svc := NewSearchService(Deps{
		Repo:      repo,
		Cache:     cache.New(""),
		FlightCli: nil, // nil clients exercise the "catalog missing" fallback
		HotelCli:  nil,
		Logger:    slog.New(slog.NewTextHandler(io.Discard, nil)),
	}).(*searchService)
	return svc, repo
}

func TestSearch_BlankQueryReturnsEmpty(t *testing.T) {
	svc, _ := newSvc(t)
	res, err := svc.Search(context.Background(), SearchInput{Query: "   ", Kind: KindAll})
	if err != nil {
		t.Fatal(err)
	}
	if res.FlightTotal != 0 || res.HotelTotal != 0 {
		t.Errorf("blank query should return empty result, got %+v", res)
	}
}

func TestSearch_NilCatalogsDontCrash(t *testing.T) {
	svc, _ := newSvc(t)
	res, err := svc.Search(context.Background(), SearchInput{Query: "DPS", Kind: KindAll})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Flights) != 0 || len(res.Hotels) != 0 {
		t.Errorf("expected empty results when catalogs are nil, got %+v", res)
	}
}

func TestRecordSearch_PersistsEvent(t *testing.T) {
	svc, repo := newSvc(t)
	if err := svc.RecordSearch(context.Background(), "u1", "Bali", KindHotel); err != nil {
		t.Fatal(err)
	}
	if len(repo.events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(repo.events))
	}
	if repo.events[0].Query != "Bali" || repo.events[0].Kind != string(KindHotel) {
		t.Errorf("event fields wrong: %+v", repo.events[0])
	}
}

func TestRecordSearch_SkipsBlankQuery(t *testing.T) {
	svc, repo := newSvc(t)
	if err := svc.RecordSearch(context.Background(), "u1", "   ", KindAll); err != nil {
		t.Fatal(err)
	}
	if len(repo.events) != 0 {
		t.Errorf("blank query shouldn't persist, got %d events", len(repo.events))
	}
}

func TestRecordSearch_DefaultsKindToAll(t *testing.T) {
	svc, repo := newSvc(t)
	if err := svc.RecordSearch(context.Background(), "u1", "Tokyo", ""); err != nil {
		t.Fatal(err)
	}
	if repo.events[0].Kind != string(KindAll) {
		t.Errorf("empty kind should default to ALL, got %q", repo.events[0].Kind)
	}
}

func TestPopular_RespectsLimit(t *testing.T) {
	svc, repo := newSvc(t)
	repo.popular = []repository.PopularTerm{
		{Query: "Jakarta", Count: 5},
		{Query: "DPS", Count: 3},
		{Query: "SIN", Count: 2},
	}
	out, err := svc.Popular(context.Background(), 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 2 {
		t.Errorf("limit=2 should return 2 terms, got %d", len(out))
	}
	if out[0].Query != "Jakarta" {
		t.Errorf("expected Jakarta first, got %q", out[0].Query)
	}
}

func TestUserHistory_RequiresAuth(t *testing.T) {
	svc, _ := newSvc(t)
	if _, err := svc.UserHistory(context.Background(), "", 5); err == nil {
		t.Error("expected Unauthenticated when user_id is empty")
	}
}

func TestUserHistory_ScopedToUser(t *testing.T) {
	svc, repo := newSvc(t)
	repo.events = []domain.SearchEvent{
		{UserID: "u1", Query: "Bali"},
		{UserID: "u2", Query: "Tokyo"},
		{UserID: "u1", Query: "DPS"},
	}
	hist, err := svc.UserHistory(context.Background(), "u1", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(hist) != 2 {
		t.Errorf("expected 2 entries for u1, got %d", len(hist))
	}
}
