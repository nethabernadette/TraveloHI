package service

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/travelohi/services/wallet/internal/domain"
	"github.com/travelohi/services/wallet/internal/repository"
)

// fakeLedger is an in-memory LedgerRepository. The real one talks to Postgres;
// this one just stores entries in a slice and surfaces a unique-key violation
// when an idempotency key is reused. It's enough to exercise the service's
// balance math + double-spend guard + cache invalidation paths.
type fakeLedger struct {
	entries []domain.LedgerEntry
}

func (f *fakeLedger) Create(ctx context.Context, e *domain.LedgerEntry) error {
	for _, existing := range f.entries {
		if existing.IdempotencyKey != "" && existing.IdempotencyKey == e.IdempotencyKey {
			return repository.ErrDuplicate
		}
	}
	e.ID = string(rune('A' + len(f.entries)))
	f.entries = append(f.entries, *e)
	return nil
}

func (f *fakeLedger) FindByIdempotencyKey(ctx context.Context, key string) (*domain.LedgerEntry, error) {
	for i := range f.entries {
		if f.entries[i].IdempotencyKey == key {
			return &f.entries[i], nil
		}
	}
	return nil, repository.ErrNotFound
}

func (f *fakeLedger) BalanceFor(ctx context.Context, userID, currency string) (int64, error) {
	var bal int64
	for _, e := range f.entries {
		if e.UserID != userID || e.Currency != currency {
			continue
		}
		if e.Kind == "CREDIT" {
			bal += e.Amount
		} else if e.Kind == "DEBIT" {
			bal -= e.Amount
		}
	}
	return bal, nil
}

func (f *fakeLedger) ListForUser(ctx context.Context, userID string, page, pageSize int) ([]domain.LedgerEntry, int64, error) {
	var out []domain.LedgerEntry
	for _, e := range f.entries {
		if e.UserID == userID {
			out = append(out, e)
		}
	}
	return out, int64(len(out)), nil
}

type fakeCoupons struct{}

func (fakeCoupons) FindActive(ctx context.Context, code string) (*domain.Coupon, error) {
	return nil, repository.ErrNotFound
}

func (fakeCoupons) RedeemAtomically(ctx context.Context, code, userID string) (*domain.Coupon, error) {
	return nil, repository.ErrNotFound
}

func newSvc(t *testing.T) (*walletService, *fakeLedger) {
	t.Helper()
	led := &fakeLedger{}
	svc := NewWalletService(Deps{
		Ledger:          led,
		Coupons:         fakeCoupons{},
		Cache:           nil, // nil-safe
		Logger:          slog.New(slog.NewTextHandler(io.Discard, nil)),
		DefaultCurrency: "USD",
		InitialAmount:   100_000,
	}).(*walletService)
	return svc, led
}

func TestGrantInitial_ThenGetBalance(t *testing.T) {
	svc, _ := newSvc(t)
	ctx := context.Background()
	if _, err := svc.GrantInitialBalance(ctx, "u1", 0, "USD"); err != nil {
		t.Fatalf("grant: %v", err)
	}
	bal, err := svc.GetBalance(ctx, "u1", "USD")
	if err != nil {
		t.Fatalf("get balance: %v", err)
	}
	if bal != 100_000 {
		t.Errorf("balance = %d, want 100000", bal)
	}
}

func TestGrantInitial_IsIdempotent(t *testing.T) {
	svc, led := newSvc(t)
	ctx := context.Background()
	if _, err := svc.GrantInitialBalance(ctx, "u1", 0, "USD"); err != nil {
		t.Fatal(err)
	}
	// Re-grant with the same user should return the existing entry, not a new row.
	if _, err := svc.GrantInitialBalance(ctx, "u1", 0, "USD"); err != nil {
		t.Fatalf("re-grant: %v", err)
	}
	if got := len(led.entries); got != 1 {
		t.Errorf("ledger row count = %d, want 1 (idempotency reused)", got)
	}
}

func TestDebit_DeductsFromBalance(t *testing.T) {
	svc, _ := newSvc(t)
	ctx := context.Background()
	_, _ = svc.GrantInitialBalance(ctx, "u1", 0, "USD")
	_, err := svc.Debit(ctx, MoveInput{UserID: "u1", Amount: 30_000, Currency: "USD", RefType: "ORDER", RefID: "ord-1", IdempotencyKey: "k1"})
	if err != nil {
		t.Fatalf("debit: %v", err)
	}
	bal, _ := svc.GetBalance(ctx, "u1", "USD")
	if bal != 70_000 {
		t.Errorf("balance after debit = %d, want 70000", bal)
	}
}

func TestDebit_PreventsDoubleSpend_ViaIdempotency(t *testing.T) {
	svc, led := newSvc(t)
	ctx := context.Background()
	_, _ = svc.GrantInitialBalance(ctx, "u1", 0, "USD")
	first, _ := svc.Debit(ctx, MoveInput{UserID: "u1", Amount: 30_000, Currency: "USD", IdempotencyKey: "same-key"})
	second, _ := svc.Debit(ctx, MoveInput{UserID: "u1", Amount: 30_000, Currency: "USD", IdempotencyKey: "same-key"})
	if first == nil || second == nil {
		t.Fatal("both debits should return an entry")
	}
	if first.ID != second.ID {
		t.Errorf("second debit returned a new row (%s) instead of the existing one (%s) — idempotency failed", second.ID, first.ID)
	}
	bal, _ := svc.GetBalance(ctx, "u1", "USD")
	if bal != 70_000 {
		t.Errorf("balance = %d after duplicate debit, want 70000 (no double-debit)", bal)
	}
	if got := len(led.entries); got != 2 { // 1 grant + 1 debit
		t.Errorf("ledger row count = %d, want 2", got)
	}
}

func TestDebit_InsufficientFunds(t *testing.T) {
	svc, _ := newSvc(t)
	ctx := context.Background()
	_, _ = svc.GrantInitialBalance(ctx, "u1", 0, "USD")
	_, err := svc.Debit(ctx, MoveInput{UserID: "u1", Amount: 999_999_999, Currency: "USD", IdempotencyKey: "huge"})
	if err == nil {
		t.Fatal("expected insufficient-funds error")
	}
}

func TestCredit_AddsToBalance(t *testing.T) {
	svc, _ := newSvc(t)
	ctx := context.Background()
	_, _ = svc.Credit(ctx, MoveInput{UserID: "u1", Amount: 2_500, Currency: "USD", RefType: "PRIZE", RefID: "match-1", IdempotencyKey: "p1"})
	bal, _ := svc.GetBalance(ctx, "u1", "USD")
	if bal != 2_500 {
		t.Errorf("balance = %d, want 2500", bal)
	}
}

func TestValidateMove_RequiredFields(t *testing.T) {
	cases := []struct {
		name string
		in   MoveInput
	}{
		{"missing user", MoveInput{Amount: 100, IdempotencyKey: "k"}},
		{"missing key", MoveInput{UserID: "u", Amount: 100}},
		{"zero amount", MoveInput{UserID: "u", IdempotencyKey: "k"}},
		{"negative amount", MoveInput{UserID: "u", Amount: -1, IdempotencyKey: "k"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := validateMove(c.in); err == nil {
				t.Errorf("expected validation error for %+v", c.in)
			}
		})
	}
}

func TestDefaultRef(t *testing.T) {
	if defaultRef("") != "ADJUSTMENT" {
		t.Errorf("empty ref should default to ADJUSTMENT, got %q", defaultRef(""))
	}
	if defaultRef("ORDER") != "ORDER" {
		t.Errorf("explicit ref should be passed through, got %q", defaultRef("ORDER"))
	}
}
