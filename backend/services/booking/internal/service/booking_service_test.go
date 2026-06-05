package service

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/travelohi/services/booking/internal/domain"
	"github.com/travelohi/services/booking/internal/repository"
	"google.golang.org/grpc/metadata"
)

// ---- fakes ----------------------------------------------------------------

type fakeCarts struct {
	carts map[string]*domain.Cart
	items map[string][]domain.CartItem
}

func newFakeCarts() *fakeCarts {
	return &fakeCarts{carts: map[string]*domain.Cart{}, items: map[string][]domain.CartItem{}}
}

func (f *fakeCarts) Upsert(ctx context.Context, c *domain.Cart) error {
	f.carts[c.UserID] = c
	return nil
}
func (f *fakeCarts) Get(ctx context.Context, userID string) (*domain.Cart, error) {
	if c, ok := f.carts[userID]; ok {
		return c, nil
	}
	return nil, repository.ErrNotFound
}
func (f *fakeCarts) ListItems(ctx context.Context, userID string) ([]domain.CartItem, error) {
	return f.items[userID], nil
}
func (f *fakeCarts) GetItem(ctx context.Context, userID, itemID string) (*domain.CartItem, error) {
	for i := range f.items[userID] {
		if f.items[userID][i].ID == itemID {
			it := f.items[userID][i]
			return &it, nil
		}
	}
	return nil, repository.ErrNotFound
}
func (f *fakeCarts) UpdateHotelDates(ctx context.Context, userID, itemID string, checkIn, checkOut *time.Time, unitPrice int64, displayName string) error {
	for i := range f.items[userID] {
		if f.items[userID][i].ID == itemID {
			f.items[userID][i].CheckInDate = checkIn
			f.items[userID][i].CheckOutDate = checkOut
			f.items[userID][i].UnitPrice = unitPrice
			f.items[userID][i].DisplayName = displayName
			return nil
		}
	}
	return repository.ErrNotFound
}
func (f *fakeCarts) AddItem(ctx context.Context, item *domain.CartItem) error {
	f.items[item.UserID] = append(f.items[item.UserID], *item)
	return nil
}
func (f *fakeCarts) UpdateItemQuantity(ctx context.Context, userID, itemID string, qty int) error {
	return nil
}
func (f *fakeCarts) DeleteItem(ctx context.Context, userID, itemID string) error      { return nil }
func (f *fakeCarts) ClearItems(ctx context.Context, userID string) error              { f.items[userID] = nil; return nil }
func (f *fakeCarts) ClearPromo(ctx context.Context, userID string) error              { if c, ok := f.carts[userID]; ok { c.PromoCode = "" }; return nil }

type fakePromos struct {
	codes      map[string]*domain.PromoCode
	redeemErr  error // override for the next RedeemAtomically call
	redeemed   map[string]bool // code|user -> true
}

func newFakePromos() *fakePromos {
	return &fakePromos{codes: map[string]*domain.PromoCode{}, redeemed: map[string]bool{}}
}

func (f *fakePromos) List(ctx context.Context) ([]domain.PromoCode, error) {
	var out []domain.PromoCode
	for _, p := range f.codes {
		out = append(out, *p)
	}
	return out, nil
}
func (f *fakePromos) Get(ctx context.Context, code string) (*domain.PromoCode, error) {
	if p, ok := f.codes[code]; ok {
		return p, nil
	}
	return nil, repository.ErrNotFound
}
func (f *fakePromos) Insert(ctx context.Context, p *domain.PromoCode) error {
	f.codes[p.Code] = p
	return nil
}
func (f *fakePromos) Update(ctx context.Context, p *domain.PromoCode) error {
	if _, ok := f.codes[p.Code]; !ok {
		return repository.ErrNotFound
	}
	f.codes[p.Code] = p
	return nil
}
func (f *fakePromos) RedeemAtomically(ctx context.Context, code, userID, orderID string) (*domain.PromoCode, error) {
	if f.redeemErr != nil {
		return nil, f.redeemErr
	}
	key := code + "|" + userID
	if f.redeemed[key] {
		return nil, repository.ErrDuplicate
	}
	p, ok := f.codes[code]
	if !ok {
		return nil, repository.ErrNotFound
	}
	f.redeemed[key] = true
	p.RedeemedCount++
	return p, nil
}

type fakeOrders struct {
	created []*domain.Order
	items   []domain.OrderItem
	statuses map[string]string
}

func newFakeOrders() *fakeOrders {
	return &fakeOrders{statuses: map[string]string{}}
}

func (f *fakeOrders) CreateWithItems(ctx context.Context, o *domain.Order, items []domain.OrderItem) error {
	if o.ID == "" {
		o.ID = "order-" + o.UserID
	}
	f.created = append(f.created, o)
	f.items = append(f.items, items...)
	return nil
}
func (f *fakeOrders) List(ctx context.Context, userID string, page, pageSize int) ([]domain.Order, int64, error) {
	var out []domain.Order
	for _, o := range f.created {
		if o.UserID == userID {
			out = append(out, *o)
		}
	}
	return out, int64(len(out)), nil
}
func (f *fakeOrders) Get(ctx context.Context, userID, orderID string) (*domain.Order, []domain.OrderItem, error) {
	for _, o := range f.created {
		if o.ID == orderID && o.UserID == userID {
			return o, f.items, nil
		}
	}
	return nil, nil, repository.ErrNotFound
}
func (f *fakeOrders) ItemsForOrders(ctx context.Context, orderIDs []string) (map[string][]domain.OrderItem, error) {
	want := map[string]bool{}
	for _, id := range orderIDs {
		want[id] = true
	}
	out := map[string][]domain.OrderItem{}
	for _, it := range f.items {
		if want[it.OrderID] {
			out[it.OrderID] = append(out[it.OrderID], it)
		}
	}
	return out, nil
}
func (f *fakeOrders) SetStatus(ctx context.Context, id, statusStr string) error {
	f.statuses[id] = statusStr
	return nil
}

// ---- helpers --------------------------------------------------------------

func newBookingSvc(t *testing.T) (*bookingService, *fakeCarts, *fakePromos, *fakeOrders) {
	t.Helper()
	carts := newFakeCarts()
	promos := newFakePromos()
	orders := newFakeOrders()
	svc := NewBookingService(Deps{
		Carts:    carts,
		Promos:   promos,
		Orders:   orders,
		Cache:    nil,
		Flight:   nil,
		Hotel:    nil,
		Wallet:   nil,
		Email:    nil,
		Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		Currency: "USD",
	}).(*bookingService)
	return svc, carts, promos, orders
}


func seedFlightItem(c *fakeCarts, userID string, expired bool) {
	exp := time.Now().UTC().Add(24 * time.Hour)
	if expired {
		exp = time.Now().UTC().Add(-1 * time.Hour)
	}
	c.carts[userID] = &domain.Cart{UserID: userID, Currency: "USD"}
	c.items[userID] = []domain.CartItem{
		{ID: "ci-1", UserID: userID, Kind: "FLIGHT", RefID: "fl-1", DisplayName: "QZ-401", Quantity: 1, UnitPrice: 5200, Currency: "USD", ExpiresAt: &exp},
	}
}

// ---- tests ----------------------------------------------------------------

func TestCartView_AggregatesSubtotal(t *testing.T) {
	svc, carts, _, _ := newBookingSvc(t)
	seedFlightItem(carts, "u1", false)
	view, err := svc.GetCart(context.Background(), "u1")
	if err != nil {
		t.Fatal(err)
	}
	if view.Subtotal != 5200 {
		t.Errorf("subtotal = %d, want 5200", view.Subtotal)
	}
	if view.HasExpiredItems {
		t.Error("HasExpiredItems should be false for a fresh future flight")
	}
}

func TestCartView_FlagsExpiredItem(t *testing.T) {
	svc, carts, _, _ := newBookingSvc(t)
	seedFlightItem(carts, "u1", true)
	view, err := svc.GetCart(context.Background(), "u1")
	if err != nil {
		t.Fatal(err)
	}
	if !view.HasExpiredItems {
		t.Error("HasExpiredItems should be true for a past-departure flight")
	}
}

func TestCheckout_RejectsEmptyCart(t *testing.T) {
	svc, _, _, _ := newBookingSvc(t)
	_, _, err := svc.Checkout(context.Background(), CheckoutInput{UserID: "u1", PaymentMethod: "CARD", PaymentMethodID: "card-1", IdempotencyKey: "k1"})
	if err == nil {
		t.Fatal("expected error for empty cart")
	}
}

func TestCheckout_RejectsExpiredItems(t *testing.T) {
	svc, carts, _, _ := newBookingSvc(t)
	seedFlightItem(carts, "u1", true)
	_, _, err := svc.Checkout(context.Background(), CheckoutInput{UserID: "u1", PaymentMethod: "CARD", PaymentMethodID: "card-1", IdempotencyKey: "k1"})
	if err == nil {
		t.Fatal("expected error when cart has expired items")
	}
}

func TestCheckout_AppliesPromo_AndConfirmsOnCard(t *testing.T) {
	svc, carts, promos, orders := newBookingSvc(t)
	seedFlightItem(carts, "u1", false)
	carts.carts["u1"].PromoCode = "SAVE20"
	promos.codes["SAVE20"] = &domain.PromoCode{Code: "SAVE20", DiscountAmount: 2000, Currency: "USD", MaxRedemptions: 100}

	order, _, err := svc.Checkout(context.Background(), CheckoutInput{UserID: "u1", PaymentMethod: "CARD", PaymentMethodID: "card-1", IdempotencyKey: "k1"})
	if err != nil {
		t.Fatalf("checkout: %v", err)
	}
	if order.Total != 3200 { // 5200 - 2000
		t.Errorf("total = %d, want 3200", order.Total)
	}
	if orders.statuses[order.ID] != "CONFIRMED" {
		t.Errorf("expected order CONFIRMED, statuses = %+v", orders.statuses)
	}
}

func TestCheckout_PromoSingleUsePerUser(t *testing.T) {
	svc, carts, promos, orders := newBookingSvc(t)
	seedFlightItem(carts, "u1", false)
	carts.carts["u1"].PromoCode = "ONEOFF"
	promos.codes["ONEOFF"] = &domain.PromoCode{Code: "ONEOFF", DiscountAmount: 500, Currency: "USD", MaxRedemptions: 100}

	// First checkout — promo redeems.
	if _, _, err := svc.Checkout(context.Background(), CheckoutInput{UserID: "u1", PaymentMethod: "CARD", PaymentMethodID: "card-1", IdempotencyKey: "k1"}); err != nil {
		t.Fatalf("first checkout: %v", err)
	}
	// Re-seed cart for the second attempt with the same promo.
	seedFlightItem(carts, "u1", false)
	carts.carts["u1"].PromoCode = "ONEOFF"

	_, _, err := svc.Checkout(context.Background(), CheckoutInput{UserID: "u1", PaymentMethod: "CARD", PaymentMethodID: "card-1", IdempotencyKey: "k2"})
	if err == nil {
		t.Fatal("expected second redemption of the same promo by the same user to fail")
	}
	// Order should have been rolled back to CANCELLED.
	var cancelled bool
	for _, s := range orders.statuses {
		if s == "CANCELLED" {
			cancelled = true
		}
	}
	if !cancelled {
		t.Errorf("expected the duplicate-promo order to be CANCELLED, statuses = %+v", orders.statuses)
	}
}

// ---- pure helpers ---------------------------------------------------------

func TestMin64(t *testing.T) {
	if min64(2, 5) != 2 {
		t.Errorf("min64(2,5) = %d, want 2", min64(2, 5))
	}
	if min64(8, 3) != 3 {
		t.Errorf("min64(8,3) = %d, want 3", min64(8, 3))
	}
	if min64(7, 7) != 7 {
		t.Errorf("min64(7,7) = %d, want 7", min64(7, 7))
	}
}

func TestForwardAuth_CopiesBearer(t *testing.T) {
	in := metadata.New(map[string]string{"authorization": "Bearer abc"})
	ctx := metadata.NewIncomingContext(context.Background(), in)
	out := forwardAuth(ctx)
	md, ok := metadata.FromOutgoingContext(out)
	if !ok {
		t.Fatal("expected outgoing metadata after forwardAuth")
	}
	if got := md.Get("authorization"); len(got) == 0 || got[0] != "Bearer abc" {
		t.Errorf("bearer not forwarded: %v", got)
	}
}

func TestForwardAuth_NoOpWhenNoBearer(t *testing.T) {
	out := forwardAuth(context.Background())
	md, _ := metadata.FromOutgoingContext(out)
	if md != nil && len(md.Get("authorization")) > 0 {
		t.Errorf("expected no authorization in outgoing context, got %v", md)
	}
}
