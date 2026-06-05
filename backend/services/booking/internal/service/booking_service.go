package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/travelohi/services/booking/internal/cache"
	"github.com/travelohi/services/booking/internal/domain"
	emailpb "github.com/travelohi/services/booking/internal/pb/email"
	flightpb "github.com/travelohi/services/booking/internal/pb/flight"
	hotelpb "github.com/travelohi/services/booking/internal/pb/hotel"
	walletpb "github.com/travelohi/services/booking/internal/pb/wallet"
	"github.com/travelohi/services/booking/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// forwardAuth copies the caller's "authorization" metadata onto the outgoing
// context. Downstream services that require a JWT (e.g. wallet.Debit)
// re-validate it against auth-service and agree with us on the user_id.
func forwardAuth(ctx context.Context) context.Context {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ctx
	}
	auth := md.Get("authorization")
	if len(auth) == 0 {
		return ctx
	}
	return metadata.AppendToOutgoingContext(ctx, "authorization", auth[0])
}

var (
	ErrCartEmpty       = errors.New("cart is empty")
	ErrCartExpired     = errors.New("cart has expired items")
	ErrPromoInvalid    = errors.New("promo invalid or fully redeemed")
	ErrPromoUsed       = errors.New("promo already redeemed by this user")
	ErrUnknownRef      = errors.New("unknown reference id")
	ErrPaymentRequired = errors.New("payment method required")
)

const (
	cartCacheTTL = 60 * time.Second
)

type AddInput struct {
	Kind     string // "FLIGHT" | "HOTEL"
	RefID    string
	Quantity int
	// SeatID + LuggageAddonID are optional flight-only extras the caller has
	// picked. The service resolves them against flight-service, refuses on a
	// taken seat, folds their prices into UnitPrice, and suffixes the seat /
	// luggage labels onto DisplayName so the cart row is self-describing
	// without any per-item metadata table.
	SeatID         string
	LuggageAddonID string
	// CheckInDate + CheckOutDate are hotel-only stay dates as ISO YYYY-MM-DD
	// strings. When both are set, lookupCatalog computes nights and uses
	// unit_price = room.base_price × nights. Validation: check_out strictly
	// after check_in. Empty = the legacy single-night behavior.
	CheckInDate  string
	CheckOutDate string
}

type CheckoutInput struct {
	UserID         string
	UserEmail      string // for receipt
	PaymentMethod  string // "WALLET" | "CARD"
	IdempotencyKey string
	// PaymentMethodID is the user-service payment_methods.id picked by the
	// user on the cart. Required when PaymentMethod=="CARD" — the service
	// rejects the request when missing as a server-side defense over the
	// frontend gate. WALLET callers may leave it empty.
	PaymentMethodID string
}

type CartView struct {
	Cart            *domain.Cart
	Items           []domain.CartItem
	Promo           *domain.PromoCode
	Subtotal        int64
	Discount        int64
	Total           int64
	HasExpiredItems bool
}

// UpdateInput represents an optional, additive patch to an existing cart
// item. Empty / zero-valued fields mean "leave that field alone". Dates,
// when both supplied, trigger a HOTEL price recompute against the live
// room rate via lookupCatalog.
type UpdateInput struct {
	Quantity     int
	CheckInDate  string
	CheckOutDate string
}

type BookingService interface {
	AddToCart(ctx context.Context, userID string, in AddInput) (*CartView, error)
	GetCart(ctx context.Context, userID string) (*CartView, error)
	UpdateCartItem(ctx context.Context, userID, itemID string, in UpdateInput) (*CartView, error)
	RemoveCartItem(ctx context.Context, userID, itemID string) (*CartView, error)
	ApplyPromo(ctx context.Context, userID, code string) (*CartView, error)

	ListPromoCodes(ctx context.Context) ([]domain.PromoCode, error)
	CreatePromoCode(ctx context.Context, p *domain.PromoCode) error
	UpdatePromoCode(ctx context.Context, code string, discount int64, expiresAt *time.Time, maxRedemptions int) (*domain.PromoCode, error)

	Checkout(ctx context.Context, in CheckoutInput) (*domain.Order, []domain.OrderItem, error)
	GetOrders(ctx context.Context, userID string, page, pageSize int) ([]domain.Order, int64, error)
	// GetOrderItems batch-loads line items for the given order ids, grouped by
	// order id. The order LIST uses it to attach each order's items (so the
	// client can filter flights vs hotels) without an N+1 fetch.
	GetOrderItems(ctx context.Context, orderIDs []string) (map[string][]domain.OrderItem, error)
	GetOrder(ctx context.Context, userID, orderID string) (*domain.Order, []domain.OrderItem, error)
}

type bookingService struct {
	carts    repository.CartRepository
	promos   repository.PromoRepository
	orders   repository.OrderRepository
	cache    *cache.Cache
	flight   flightpb.FlightServiceClient
	hotel    hotelpb.HotelServiceClient
	wallet   walletpb.WalletServiceClient
	email    emailpb.EmailServiceClient
	logger   *slog.Logger
	currency string
}

type Deps struct {
	Carts    repository.CartRepository
	Promos   repository.PromoRepository
	Orders   repository.OrderRepository
	Cache    *cache.Cache
	Flight   flightpb.FlightServiceClient
	Hotel    hotelpb.HotelServiceClient
	Wallet   walletpb.WalletServiceClient
	Email    emailpb.EmailServiceClient
	Logger   *slog.Logger
	Currency string
}

func NewBookingService(d Deps) BookingService {
	if d.Currency == "" {
		d.Currency = "USD"
	}
	return &bookingService{
		carts: d.Carts, promos: d.Promos, orders: d.Orders,
		cache: d.Cache, flight: d.Flight, hotel: d.Hotel,
		wallet: d.Wallet, email: d.Email,
		logger: d.Logger, currency: d.Currency,
	}
}

// ---------------------------------------------------------------------------
// Cart
// ---------------------------------------------------------------------------

func (s *bookingService) AddToCart(ctx context.Context, userID string, in AddInput) (*CartView, error) {
	if userID == "" {
		return nil, status.Error(codes.Unauthenticated, "missing user")
	}
	if in.Quantity <= 0 {
		in.Quantity = 1
	}

	item, err := s.lookupCatalog(ctx, userID, in)
	if err != nil {
		return nil, err
	}

	if _, err := s.carts.Get(ctx, userID); errors.Is(err, repository.ErrNotFound) {
		if err := s.carts.Upsert(ctx, &domain.Cart{UserID: userID, Currency: s.currency}); err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
	} else if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	if err := s.carts.AddItem(ctx, item); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	s.invalidateCart(userID)
	return s.cartView(ctx, userID)
}

func (s *bookingService) GetCart(ctx context.Context, userID string) (*CartView, error) {
	return s.cartView(ctx, userID)
}

// UpdateCartItem applies an additive patch: quantity (when > 0) and / or a
// new hotel stay window. Hotel-date edits trigger a re-lookup of the live
// room rate so unit_price stays correct, then persist the new dates + price
// in one transaction.
func (s *bookingService) UpdateCartItem(ctx context.Context, userID, itemID string, in UpdateInput) (*CartView, error) {
	if in.Quantity > 0 || (in.Quantity == 0 && in.CheckInDate == "" && in.CheckOutDate == "") {
		// Legacy quantity path. Quantity == 0 in the old proto means "remove";
		// preserve that semantic. When neither dates nor a quantity are
		// supplied this still touches the row so cache eviction fires.
		if err := s.carts.UpdateItemQuantity(ctx, userID, itemID, in.Quantity); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, status.Error(codes.NotFound, "cart item not found")
			}
			return nil, status.Error(codes.Internal, err.Error())
		}
	}

	// Hotel-date edit. Both dates required together; one alone is ambiguous.
	if in.CheckInDate != "" && in.CheckOutDate != "" {
		// Look up the existing row to recover Kind + RefID (room_type ref).
		// Only HOTEL items support dates; FLIGHT items get InvalidArgument.
		item, err := s.carts.GetItem(ctx, userID, itemID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, status.Error(codes.NotFound, "cart item not found")
			}
			return nil, status.Error(codes.Internal, err.Error())
		}
		if item.Kind != "HOTEL" {
			return nil, status.Error(codes.InvalidArgument, "date edits only apply to hotel items")
		}
		// Reuse lookupCatalog to get the recomputed label + unit_price +
		// parsed-and-validated date pointers. Identical pricing rules as
		// AddToCart, single source of truth.
		repriced, err := s.lookupCatalog(ctx, userID, AddInput{
			Kind:         "HOTEL",
			RefID:        item.RefID,
			Quantity:     item.Quantity,
			CheckInDate:  in.CheckInDate,
			CheckOutDate: in.CheckOutDate,
		})
		if err != nil {
			return nil, err
		}
		if err := s.carts.UpdateHotelDates(ctx, userID, itemID, repriced.CheckInDate, repriced.CheckOutDate, repriced.UnitPrice, repriced.DisplayName); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, status.Error(codes.NotFound, "cart item not found")
			}
			return nil, status.Error(codes.Internal, err.Error())
		}
	}

	s.invalidateCart(userID)
	return s.cartView(ctx, userID)
}

func (s *bookingService) RemoveCartItem(ctx context.Context, userID, itemID string) (*CartView, error) {
	if err := s.carts.DeleteItem(ctx, userID, itemID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "cart item not found")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	s.invalidateCart(userID)
	return s.cartView(ctx, userID)
}

func (s *bookingService) ApplyPromo(ctx context.Context, userID, code string) (*CartView, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		// Empty code clears the promo without erroring.
		_ = s.carts.ClearPromo(ctx, userID)
		s.invalidateCart(userID)
		return s.cartView(ctx, userID)
	}
	p, err := s.promos.Get(ctx, code)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.NotFound, ErrPromoInvalid.Error())
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	if p.ExpiresAt != nil && p.ExpiresAt.Before(time.Now().UTC()) {
		return nil, status.Error(codes.FailedPrecondition, ErrPromoInvalid.Error())
	}
	if p.RedeemedCount >= p.MaxRedemptions {
		return nil, status.Error(codes.FailedPrecondition, ErrPromoInvalid.Error())
	}
	if err := s.carts.Upsert(ctx, &domain.Cart{UserID: userID, PromoCode: code, Currency: s.currency}); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	s.invalidateCart(userID)
	return s.cartView(ctx, userID)
}

// ---------------------------------------------------------------------------
// Promos (admin-managed)
// ---------------------------------------------------------------------------

func (s *bookingService) ListPromoCodes(ctx context.Context) ([]domain.PromoCode, error) {
	return s.promos.List(ctx)
}

func (s *bookingService) CreatePromoCode(ctx context.Context, p *domain.PromoCode) error {
	p.Code = strings.ToUpper(strings.TrimSpace(p.Code))
	if p.Code == "" || p.DiscountAmount <= 0 {
		return status.Error(codes.InvalidArgument, "code and discount_amount required")
	}
	if p.MaxRedemptions <= 0 {
		p.MaxRedemptions = 1
	}
	if p.Currency == "" {
		p.Currency = s.currency
	}
	if err := s.promos.Insert(ctx, p); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return status.Error(codes.AlreadyExists, "promo code exists")
		}
		return status.Error(codes.Internal, err.Error())
	}
	return nil
}

// UpdatePromoCode loads the existing row, overlays the changed fields, and
// writes back. discount=0 or max_redemptions=0 means "leave unchanged".
func (s *bookingService) UpdatePromoCode(ctx context.Context, code string, discount int64, expiresAt *time.Time, maxRedemptions int) (*domain.PromoCode, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		return nil, status.Error(codes.InvalidArgument, "code required")
	}
	p, err := s.promos.Get(ctx, code)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "promo not found")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	if discount > 0 {
		p.DiscountAmount = discount
	}
	if maxRedemptions > 0 {
		p.MaxRedemptions = maxRedemptions
	}
	p.ExpiresAt = expiresAt
	if err := s.promos.Update(ctx, p); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return p, nil
}

// ---------------------------------------------------------------------------
// Checkout (the cross-service ceremony)
// ---------------------------------------------------------------------------

func (s *bookingService) Checkout(ctx context.Context, in CheckoutInput) (*domain.Order, []domain.OrderItem, error) {
	if in.UserID == "" {
		return nil, nil, status.Error(codes.Unauthenticated, "missing user")
	}
	if in.PaymentMethod == "" {
		return nil, nil, status.Error(codes.InvalidArgument, ErrPaymentRequired.Error())
	}
	// Defense-in-depth: a CARD checkout without a registered card id is
	// rejected here too, not just in the cart UI. Wallet payment doesn't
	// need an id because the wallet is uniquely identified by user_id.
	if in.PaymentMethod == "CARD" && in.PaymentMethodID == "" {
		return nil, nil, status.Error(codes.FailedPrecondition, "credit card payment requires a registered card")
	}

	cart, err := s.cartView(ctx, in.UserID)
	if err != nil {
		return nil, nil, err
	}
	if len(cart.Items) == 0 {
		return nil, nil, status.Error(codes.FailedPrecondition, ErrCartEmpty.Error())
	}
	if cart.HasExpiredItems {
		return nil, nil, status.Error(codes.FailedPrecondition, ErrCartExpired.Error())
	}

	// Build order + items snapshot from cart contents.
	order := &domain.Order{
		UserID:        in.UserID,
		Status:        "PENDING",
		PaymentMethod: in.PaymentMethod,
		PromoCode:     "",
		Discount:      cart.Discount,
		Subtotal:      cart.Subtotal,
		Total:         cart.Total,
		Currency:      s.currency,
	}
	if cart.Promo != nil {
		order.PromoCode = cart.Promo.Code
	}
	// Capture the latest reservation moment across items: hotel check-out (the
	// stay's end) or flight departure (ExpiresAt). This becomes the order's
	// reservation_date — the moment it ages out of "ongoing" into "expired".
	var reservation *time.Time
	consider := func(t *time.Time) {
		if t == nil {
			return
		}
		if reservation == nil || t.After(*reservation) {
			reservation = t
		}
	}
	items := make([]domain.OrderItem, len(cart.Items))
	for i, ci := range cart.Items {
		items[i] = domain.OrderItem{
			Kind: ci.Kind, RefID: ci.RefID, DisplayName: ci.DisplayName,
			Quantity: ci.Quantity, UnitPrice: ci.UnitPrice,
		}
		if ci.Kind == "HOTEL" && ci.CheckOutDate != nil {
			consider(ci.CheckOutDate)
		} else {
			consider(ci.ExpiresAt) // flight departure (or generic expiry)
		}
	}
	order.ReservationDate = reservation
	if err := s.orders.CreateWithItems(ctx, order, items); err != nil {
		return nil, nil, status.Error(codes.Internal, err.Error())
	}

	// 1) Redeem promo (atomic — fails if already used by this user).
	if order.PromoCode != "" {
		if _, err := s.promos.RedeemAtomically(ctx, order.PromoCode, in.UserID, order.ID); err != nil {
			_ = s.orders.SetStatus(ctx, order.ID, "CANCELLED")
			switch {
			case errors.Is(err, repository.ErrDuplicate):
				return nil, nil, status.Error(codes.AlreadyExists, ErrPromoUsed.Error())
			case errors.Is(err, repository.ErrNotFound):
				return nil, nil, status.Error(codes.FailedPrecondition, ErrPromoInvalid.Error())
			default:
				return nil, nil, status.Error(codes.Internal, err.Error())
			}
		}
	}

	// 2) Charge. For WALLET we hit wallet-service.Debit with the caller-provided
	//    idempotency key; CARD is a mock — we accept anything and move on.
	switch in.PaymentMethod {
	case "WALLET":
		if s.wallet == nil {
			_ = s.orders.SetStatus(ctx, order.ID, "CANCELLED")
			return nil, nil, status.Error(codes.Unavailable, "wallet-service unreachable")
		}
		idem := in.IdempotencyKey
		if idem == "" {
			idem = "checkout:" + order.ID
		}
		if _, err := s.wallet.Debit(forwardAuth(ctx), &walletpb.DebitRequest{
			UserId:         in.UserID,
			Amount:         order.Total,
			Currency:       order.Currency,
			RefType:        walletpb.LedgerRef_BOOKING,
			RefId:          order.ID,
			IdempotencyKey: idem,
			Reason:         fmt.Sprintf("Booking %s", order.ID[:8]),
		}); err != nil {
			_ = s.orders.SetStatus(ctx, order.ID, "CANCELLED")
			return nil, nil, fmt.Errorf("wallet debit: %w", err)
		}
	case "CARD":
		// mock — production would call a PSP here using the stored token.
	default:
		_ = s.orders.SetStatus(ctx, order.ID, "CANCELLED")
		return nil, nil, status.Error(codes.InvalidArgument, "unsupported payment method")
	}

	// 3) Commit + housekeeping.
	if err := s.orders.SetStatus(ctx, order.ID, "CONFIRMED"); err != nil {
		s.logger.Warn("set order status failed", "order_id", order.ID, "err", err)
	}
	order.Status = "CONFIRMED"
	if err := s.carts.ClearItems(ctx, in.UserID); err != nil {
		s.logger.Warn("clear cart failed", "err", err)
	}
	if err := s.carts.ClearPromo(ctx, in.UserID); err != nil {
		s.logger.Warn("clear promo failed", "err", err)
	}
	s.invalidateCart(in.UserID)

	// 4) Best-effort receipt email.
	if s.email != nil && in.UserEmail != "" {
		if _, err := s.email.SendPaymentReceipt(ctx, &emailpb.SendPaymentReceiptRequest{
			ToEmail:       in.UserEmail,
			FirstName:     "",
			OrderId:       order.ID,
			TotalAmount:   fmt.Sprintf("%.2f", float64(order.Total)/100.0),
			Currency:      order.Currency,
			PaymentMethod: in.PaymentMethod,
		}); err != nil {
			s.logger.Warn("email receipt failed", "order_id", order.ID, "err", err)
		}
	}

	return order, items, nil
}

func (s *bookingService) GetOrders(ctx context.Context, userID string, page, pageSize int) ([]domain.Order, int64, error) {
	return s.orders.List(ctx, userID, page, pageSize)
}

func (s *bookingService) GetOrderItems(ctx context.Context, orderIDs []string) (map[string][]domain.OrderItem, error) {
	return s.orders.ItemsForOrders(ctx, orderIDs)
}

func (s *bookingService) GetOrder(ctx context.Context, userID, orderID string) (*domain.Order, []domain.OrderItem, error) {
	o, items, err := s.orders.Get(ctx, userID, orderID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, nil, status.Error(codes.NotFound, "order not found")
		}
		return nil, nil, status.Error(codes.Internal, err.Error())
	}
	return o, items, nil
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// lookupCatalog asks flight-service / hotel-service for the live price + label
// so cart items are pre-validated and self-describing.
func (s *bookingService) lookupCatalog(ctx context.Context, userID string, in AddInput) (*domain.CartItem, error) {
	switch in.Kind {
	case "FLIGHT":
		if s.flight == nil {
			return nil, status.Error(codes.Unavailable, "flight-service unreachable")
		}
		f, err := s.flight.GetFlight(ctx, &flightpb.GetFlightRequest{Id: in.RefID})
		if err != nil {
			return nil, fmt.Errorf("flight lookup: %w", err)
		}
		exp := time.Unix(f.GetDepartureAt(), 0).UTC()
		unit := f.GetBasePrice()
		label := fmt.Sprintf("%s %s · %s → %s", f.GetAirline().GetCode(), f.GetFlightNumber(), f.GetOrigin().GetCode(), f.GetDestination().GetCode())

		// Optional seat resolution. We fetch the seat map once and find the
		// requested seat. Refusing here (rather than relying on the FE-only
		// "disabled" attribute) means a forged AddToCart can't bypass the
		// "booked seats can't be selected" rule.
		if in.SeatID != "" {
			sm, smErr := s.flight.GetSeatMap(ctx, &flightpb.GetSeatMapRequest{FlightId: f.GetId()})
			if smErr != nil {
				return nil, fmt.Errorf("seat-map lookup: %w", smErr)
			}
			var picked *flightpb.Seat
			for _, st := range sm.GetSeats() {
				if st.GetId() == in.SeatID {
					picked = st
					break
				}
			}
			if picked == nil {
				return nil, status.Error(codes.NotFound, "seat not found on this flight")
			}
			if picked.GetIsTaken() {
				return nil, status.Error(codes.FailedPrecondition, "seat is already taken")
			}
			unit += picked.GetPriceAddon()
			label = fmt.Sprintf("%s · %d%s (%s)", label, picked.GetRow(), picked.GetCol(), picked.GetClass())
		}

		// Optional luggage add-on resolution. Same defense-in-depth pattern.
		if in.LuggageAddonID != "" {
			lo, loErr := s.flight.GetLuggageOptions(ctx, &flightpb.GetLuggageOptionsRequest{FlightId: f.GetId()})
			if loErr != nil {
				return nil, fmt.Errorf("luggage lookup: %w", loErr)
			}
			var lop *flightpb.LuggageOption
			for _, o := range lo.GetOptions() {
				if o.GetId() == in.LuggageAddonID {
					lop = o
					break
				}
			}
			if lop == nil {
				return nil, status.Error(codes.NotFound, "luggage option not found on this flight")
			}
			unit += lop.GetPrice()
			label = fmt.Sprintf("%s · %dkg luggage", label, lop.GetWeightKg())
		}

		return &domain.CartItem{
			UserID:      userID,
			Kind:        "FLIGHT",
			RefID:       f.GetId(),
			DisplayName: label,
			Quantity:    in.Quantity,
			UnitPrice:   unit,
			Currency:    f.GetCurrency(),
			ExpiresAt:   &exp,
		}, nil
	case "HOTEL":
		if s.hotel == nil {
			return nil, status.Error(codes.Unavailable, "hotel-service unreachable")
		}
		// in.RefID is room_type_id; we resolve it via GetRooms on its parent hotel.
		// But we don't know the hotel id upfront — so accept the convention
		// "<hotel_id>:<room_type_id>" for HOTEL items.
		hotelID, roomID, ok := strings.Cut(in.RefID, ":")
		if !ok {
			return nil, status.Errorf(codes.InvalidArgument, "hotel ref_id must be \"<hotel_id>:<room_type_id>\"")
		}
		rooms, err := s.hotel.GetRooms(ctx, &hotelpb.GetRoomsRequest{HotelId: hotelID})
		if err != nil {
			return nil, fmt.Errorf("hotel lookup: %w", err)
		}
		hotel, err := s.hotel.GetHotel(ctx, &hotelpb.GetHotelRequest{Id: hotelID})
		if err != nil {
			return nil, fmt.Errorf("hotel lookup: %w", err)
		}
		var match *hotelpb.RoomType
		for _, r := range rooms.GetRooms() {
			if r.GetId() == roomID {
				match = r
				break
			}
		}
		if match == nil {
			return nil, status.Error(codes.NotFound, "room type not found")
		}
		// Stay-window handling. When both dates are supplied we compute
		// nights and use unit_price = room.base_price × nights so the cart
		// row carries the true stay cost; refresh-safe because the dates
		// are persisted alongside. Empty dates → legacy one-night fallback.
		nights := 1
		var checkIn, checkOut *time.Time
		if in.CheckInDate != "" && in.CheckOutDate != "" {
			ci, err := time.Parse("2006-01-02", in.CheckInDate)
			if err != nil {
				return nil, status.Errorf(codes.InvalidArgument, "check_in_date must be YYYY-MM-DD: %v", err)
			}
			co, err := time.Parse("2006-01-02", in.CheckOutDate)
			if err != nil {
				return nil, status.Errorf(codes.InvalidArgument, "check_out_date must be YYYY-MM-DD: %v", err)
			}
			if !co.After(ci) {
				return nil, status.Error(codes.InvalidArgument, "check_out_date must be after check_in_date")
			}
			n := int(co.Sub(ci).Hours() / 24)
			if n < 1 {
				n = 1
			}
			nights = n
			checkIn = &ci
			checkOut = &co
		}
		label := fmt.Sprintf("%s · %s", hotel.GetName(), match.GetName())
		if checkIn != nil {
			label = fmt.Sprintf("%s · %s → %s (%d nights)",
				label, checkIn.Format("Jan 2"), checkOut.Format("Jan 2"), nights)
		}
		return &domain.CartItem{
			UserID:       userID,
			Kind:         "HOTEL",
			RefID:        in.RefID,
			DisplayName:  label,
			Quantity:     in.Quantity,
			UnitPrice:    match.GetBasePrice() * int64(nights),
			Currency:     match.GetCurrency(),
			CheckInDate:  checkIn,
			CheckOutDate: checkOut,
		}, nil
	default:
		return nil, status.Error(codes.InvalidArgument, "unknown item kind")
	}
}

func (s *bookingService) cartView(ctx context.Context, userID string) (*CartView, error) {
	cart, err := s.carts.Get(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return &CartView{Cart: &domain.Cart{UserID: userID, Currency: s.currency}}, nil
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	items, err := s.carts.ListItems(ctx, userID)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	view := &CartView{Cart: cart, Items: items}
	now := time.Now().UTC()
	for i := range items {
		view.Subtotal += items[i].UnitPrice * int64(items[i].Quantity)
		if items[i].ExpiresAt != nil && items[i].ExpiresAt.Before(now) {
			view.HasExpiredItems = true
		}
	}
	if cart.PromoCode != "" {
		if p, err := s.promos.Get(ctx, cart.PromoCode); err == nil {
			view.Promo = p
			view.Discount = min64(p.DiscountAmount, view.Subtotal)
		}
	}
	view.Total = view.Subtotal - view.Discount
	if view.Total < 0 {
		view.Total = 0
	}
	return view, nil
}

func (s *bookingService) invalidateCart(userID string) {
	_ = s.cache.Delete("booking:cart:" + userID)
}

func min64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}
