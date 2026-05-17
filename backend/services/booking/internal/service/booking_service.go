package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/travelohi/backend/services/booking/internal/cache"
	"github.com/travelohi/backend/services/booking/internal/domain"
	emailpb "github.com/travelohi/backend/services/booking/internal/pb/email"
	flightpb "github.com/travelohi/backend/services/booking/internal/pb/flight"
	hotelpb "github.com/travelohi/backend/services/booking/internal/pb/hotel"
	walletpb "github.com/travelohi/backend/services/booking/internal/pb/wallet"
	"github.com/travelohi/backend/services/booking/internal/repository"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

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
	Kind     string
	RefID    string
	Quantity int
	SeatID         string
	LuggageAddonID string
	CheckInDate  string
	CheckOutDate string
}

type CheckoutInput struct {
	UserID         string
	UserEmail      string
	PaymentMethod  string
	IdempotencyKey string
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

type UpdateInput struct {
	Quantity     int
	CheckInDate  string
	CheckOutDate string
}

type BookingService interface {
	AddToCart(ctx context.Context, userID string, input AddInput) (*CartView, error)
	GetCart(ctx context.Context, userID string) (*CartView, error)
	UpdateCartItem(ctx context.Context, userID, itemID string, input UpdateInput) (*CartView, error)
	RemoveCartItem(ctx context.Context, userID, itemID string) (*CartView, error)
	ApplyPromo(ctx context.Context, userID, code string) (*CartView, error)

	ListPromoCodes(ctx context.Context) ([]domain.PromoCode, error)
	CreatePromoCode(ctx context.Context, promo *domain.PromoCode) error
	UpdatePromoCode(ctx context.Context, code string, discount int64, expiresAt *time.Time, maxRedemptions int) (*domain.PromoCode, error)

	Checkout(ctx context.Context, input CheckoutInput) (*domain.Order, []domain.OrderItem, error)
	GetOrders(ctx context.Context, userID string, page, pageSize int) ([]domain.Order, int64, error)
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

type Dependencies struct {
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

func NewBookingService(deps Dependencies) BookingService {
	if deps.Currency == "" {
		deps.Currency = "USD"
	}
	return &bookingService{
		carts: deps.Carts, promos: deps.Promos, orders: deps.Orders,
		cache: deps.Cache, flight: deps.Flight, hotel: deps.Hotel,
		wallet: deps.Wallet, email: deps.Email,
		logger: deps.Logger, currency: deps.Currency,
	}
}

func (service *bookingService) AddToCart(ctx context.Context, userID string, input AddInput) (*CartView, error) {
	if userID == "" {
		return nil, status.Error(codes.Unauthenticated, "missing user")
	}
	if input.Quantity <= 0 {
		input.Quantity = 1
	}

	item, err := service.lookupCatalog(ctx, userID, input)
	if err != nil {
		return nil, err
	}

	if _, err := service.carts.Get(ctx, userID); errors.Is(err, repository.ErrNotFound) {
		if err := service.carts.Upsert(ctx, &domain.Cart{UserID: userID, Currency: service.currency}); err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
	} else if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	if err := service.carts.AddItem(ctx, item); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	service.invalidateCart(userID)
	return service.cartView(ctx, userID)
}

func (service *bookingService) GetCart(ctx context.Context, userID string) (*CartView, error) {
	return service.cartView(ctx, userID)
}

func (service *bookingService) UpdateCartItem(ctx context.Context, userID, itemID string, input UpdateInput) (*CartView, error) {
	if input.Quantity > 0 || (input.Quantity == 0 && input.CheckInDate == "" && input.CheckOutDate == "") {
		// Legacy quantity path. Quantity == 0 in the old proto means "remove";
		// preserve that semantic. When neither dates nor a quantity are
		// supplied this still touches the row so cache eviction fires.
		if err := service.carts.UpdateItemQuantity(ctx, userID, itemID, input.Quantity); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, status.Error(codes.NotFound, "cart item not found")
			}
			return nil, status.Error(codes.Internal, err.Error())
		}
	}

	if input.CheckInDate != "" && input.CheckOutDate != "" {
		item, err := service.carts.GetItem(ctx, userID, itemID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, status.Error(codes.NotFound, "cart item not found")
			}
			return nil, status.Error(codes.Internal, err.Error())
		}
		if item.Kind != "HOTEL" {
			return nil, status.Error(codes.InvalidArgument, "date edits only apply to hotel items")
		}
		repriced, err := service.lookupCatalog(ctx, userID, AddInput{
			Kind:         "HOTEL",
			RefID:        item.RefID,
			Quantity:     item.Quantity,
			CheckInDate:  input.CheckInDate,
			CheckOutDate: input.CheckOutDate,
		})
		if err != nil {
			return nil, err
		}
		if err := service.carts.UpdateHotelDates(ctx, userID, itemID, repriced.CheckInDate, repriced.CheckOutDate, repriced.UnitPrice, repriced.DisplayName); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, status.Error(codes.NotFound, "cart item not found")
			}
			return nil, status.Error(codes.Internal, err.Error())
		}
	}

	service.invalidateCart(userID)
	return service.cartView(ctx, userID)
}

func (service *bookingService) RemoveCartItem(ctx context.Context, userID, itemID string) (*CartView, error) {
	if err := service.carts.DeleteItem(ctx, userID, itemID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "cart item not found")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	service.invalidateCart(userID)
	return service.cartView(ctx, userID)
}

func (service *bookingService) ApplyPromo(ctx context.Context, userID, code string) (*CartView, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		_ = service.carts.ClearPromo(ctx, userID)
		service.invalidateCart(userID)
		return service.cartView(ctx, userID)
	}
	promo, err := service.promos.Get(ctx, code)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.NotFound, ErrPromoInvalid.Error())
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	if promo.ExpiresAt != nil && promo.ExpiresAt.Before(time.Now().UTC()) {
		return nil, status.Error(codes.FailedPrecondition, ErrPromoInvalid.Error())
	}
	if promo.RedeemedCount >= promo.MaxRedemptions {
		return nil, status.Error(codes.FailedPrecondition, ErrPromoInvalid.Error())
	}
	if err := service.carts.Upsert(ctx, &domain.Cart{UserID: userID, PromoCode: code, Currency: service.currency}); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	service.invalidateCart(userID)
	return service.cartView(ctx, userID)
}

func (service *bookingService) ListPromoCodes(ctx context.Context) ([]domain.PromoCode, error) {
	return service.promos.List(ctx)
}

func (service *bookingService) CreatePromoCode(ctx context.Context, promo *domain.PromoCode) error {
	promo.Code = strings.ToUpper(strings.TrimSpace(promo.Code))
	if promo.Code == "" || promo.DiscountAmount <= 0 {
		return status.Error(codes.InvalidArgument, "code and discount_amount required")
	}
	if promo.MaxRedemptions <= 0 {
		promo.MaxRedemptions = 1
	}
	if promo.Currency == "" {
		promo.Currency = service.currency
	}
	if err := service.promos.Insert(ctx, promo); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return status.Error(codes.AlreadyExists, "promo code exists")
		}
		return status.Error(codes.Internal, err.Error())
	}
	return nil
}

func (service *bookingService) UpdatePromoCode(ctx context.Context, code string, discount int64, expiresAt *time.Time, maxRedemptions int) (*domain.PromoCode, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		return nil, status.Error(codes.InvalidArgument, "code required")
	}
	promo, err := service.promos.Get(ctx, code)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "promo not found")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	if discount > 0 {
		promo.DiscountAmount = discount
	}
	if maxRedemptions > 0 {
		promo.MaxRedemptions = maxRedemptions
	}
	promo.ExpiresAt = expiresAt
	if err := service.promos.Update(ctx, promo); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return promo, nil
}

func (service *bookingService) Checkout(ctx context.Context, input CheckoutInput) (*domain.Order, []domain.OrderItem, error) {
	if input.UserID == "" {
		return nil, nil, status.Error(codes.Unauthenticated, "missing user")
	}
	if input.PaymentMethod == "" {
		return nil, nil, status.Error(codes.InvalidArgument, ErrPaymentRequired.Error())
	}
	if input.PaymentMethod == "CARD" && input.PaymentMethodID == "" {
		return nil, nil, status.Error(codes.FailedPrecondition, "credit card payment requires a registered card")
	}

	cart, err := service.cartView(ctx, input.UserID)
	if err != nil {
		return nil, nil, err
	}
	if len(cart.Items) == 0 {
		return nil, nil, status.Error(codes.FailedPrecondition, ErrCartEmpty.Error())
	}
	if cart.HasExpiredItems {
		return nil, nil, status.Error(codes.FailedPrecondition, ErrCartExpired.Error())
	}

	order := &domain.Order{
		UserID:        input.UserID,
		Status:        "PENDING",
		PaymentMethod: input.PaymentMethod,
		PromoCode:     "",
		Discount:      cart.Discount,
		Subtotal:      cart.Subtotal,
		Total:         cart.Total,
		Currency:      service.currency,
	}
	if cart.Promo != nil {
		order.PromoCode = cart.Promo.Code
	}
	items := make([]domain.OrderItem, len(cart.Items))
	for i, ci := range cart.Items {
		items[i] = domain.OrderItem{
			Kind: ci.Kind, RefID: ci.RefID, DisplayName: ci.DisplayName,
			Quantity: ci.Quantity, UnitPrice: ci.UnitPrice,
		}
	}
	if err := service.orders.CreateWithItems(ctx, order, items); err != nil {
		return nil, nil, status.Error(codes.Internal, err.Error())
	}

	if order.PromoCode != "" {
		if _, err := service.promos.RedeemAtomically(ctx, order.PromoCode, input.UserID, order.ID); err != nil {
			_ = service.orders.SetStatus(ctx, order.ID, "CANCELLED")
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

	switch input.PaymentMethod {
	case "WALLET":
		if service.wallet == nil {
			_ = service.orders.SetStatus(ctx, order.ID, "CANCELLED")
			return nil, nil, status.Error(codes.Unavailable, "wallet-service unreachable")
		}
		idem := input.IdempotencyKey
		if idem == "" {
			idem = "checkout:" + order.ID
		}
		if _, err := service.wallet.Debit(forwardAuth(ctx), &walletpb.DebitRequest{
			UserId:         input.UserID,
			Amount:         order.Total,
			Currency:       order.Currency,
			RefType:        walletpb.LedgerRef_BOOKING,
			RefId:          order.ID,
			IdempotencyKey: idem,
			Reason:         fmt.Sprintf("Booking %s", order.ID[:8]),
		}); err != nil {
			_ = service.orders.SetStatus(ctx, order.ID, "CANCELLED")
			return nil, nil, fmt.Errorf("wallet debit: %w", err)
		}
	case "CARD":
	default:
		_ = service.orders.SetStatus(ctx, order.ID, "CANCELLED")
		return nil, nil, status.Error(codes.InvalidArgument, "unsupported payment method")
	}

	if err := service.orders.SetStatus(ctx, order.ID, "CONFIRMED"); err != nil {
		service.logger.Warn("set order status failed", "order_id", order.ID, "err", err)
	}
	order.Status = "CONFIRMED"
	if err := service.carts.ClearItems(ctx, input.UserID); err != nil {
		service.logger.Warn("clear cart failed", "err", err)
	}
	if err := service.carts.ClearPromo(ctx, input.UserID); err != nil {
		service.logger.Warn("clear promo failed", "err", err)
	}
	service.invalidateCart(input.UserID)

	if service.email != nil && input.UserEmail != "" {
		if _, err := service.email.SendPaymentReceipt(ctx, &emailpb.SendPaymentReceiptRequest{
			ToEmail:       input.UserEmail,
			FirstName:     "",
			OrderId:       order.ID,
			TotalAmount:   fmt.Sprintf("%.2f", float64(order.Total)/100.0),
			Currency:      order.Currency,
			PaymentMethod: input.PaymentMethod,
		}); err != nil {
			service.logger.Warn("email receipt failed", "order_id", order.ID, "err", err)
		}
	}

	return order, items, nil
}

func (service *bookingService) GetOrders(ctx context.Context, userID string, page, pageSize int) ([]domain.Order, int64, error) {
	return service.orders.List(ctx, userID, page, pageSize)
}

func (service *bookingService) GetOrder(ctx context.Context, userID, orderID string) (*domain.Order, []domain.OrderItem, error) {
	order, items, err := service.orders.Get(ctx, userID, orderID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, nil, status.Error(codes.NotFound, "order not found")
		}
		return nil, nil, status.Error(codes.Internal, err.Error())
	}
	return order, items, nil
}

func (service *bookingService) lookupCatalog(ctx context.Context, userID string, input AddInput) (*domain.CartItem, error) {
	switch input.Kind {
	case "FLIGHT":
		if service.flight == nil {
			return nil, status.Error(codes.Unavailable, "flight-service unreachable")
		}
		flight, err := service.flight.GetFlight(ctx, &flightpb.GetFlightRequest{Id: input.RefID})
		if err != nil {
			return nil, fmt.Errorf("flight lookup: %w", err)
		}
		exp := time.Unix(flight.GetDepartureAt(), 0).UTC()
		unit := flight.GetBasePrice()
		label := fmt.Sprintf("%s %s · %s → %s", flight.GetAirline().GetCode(), flight.GetFlightNumber(), flight.GetOrigin().GetCode(), flight.GetDestination().GetCode())

		if input.SeatID != "" {
			sm, smErr := service.flight.GetSeatMap(ctx, &flightpb.GetSeatMapRequest{FlightId: flight.GetId()})
			if smErr != nil {
				return nil, fmt.Errorf("seat-map lookup: %w", smErr)
			}
			var picked *flightpb.Seat
			for _, st := range sm.GetSeats() {
				if st.GetId() == input.SeatID {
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

		if input.LuggageAddonID != "" {
			lo, loErr := service.flight.GetLuggageOptions(ctx, &flightpb.GetLuggageOptionsRequest{FlightId: flight.GetId()})
			if loErr != nil {
				return nil, fmt.Errorf("luggage lookup: %w", loErr)
			}
			var lop *flightpb.LuggageOption
			for _, opt := range lo.GetOptions() {
				if opt.GetId() == input.LuggageAddonID {
					lop = opt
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
			RefID:       flight.GetId(),
			DisplayName: label,
			Quantity:    input.Quantity,
			UnitPrice:   unit,
			Currency:    flight.GetCurrency(),
			ExpiresAt:   &exp,
		}, nil
	case "HOTEL":
		if service.hotel == nil {
			return nil, status.Error(codes.Unavailable, "hotel-service unreachable")
		}
		hotelID, roomID, ok := strings.Cut(input.RefID, ":")
		if !ok {
			return nil, status.Errorf(codes.InvalidArgument, "hotel ref_id must be \"<hotel_id>:<room_type_id>\"")
		}
		rooms, err := service.hotel.GetRooms(ctx, &hotelpb.GetRoomsRequest{HotelId: hotelID})
		if err != nil {
			return nil, fmt.Errorf("hotel lookup: %w", err)
		}
		hotel, err := service.hotel.GetHotel(ctx, &hotelpb.GetHotelRequest{Id: hotelID})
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
		nights := 1
		var checkIn, checkOut *time.Time
		if input.CheckInDate != "" && input.CheckOutDate != "" {
			ci, err := time.Parse("2006-01-02", input.CheckInDate)
			if err != nil {
				return nil, status.Errorf(codes.InvalidArgument, "check_in_date must be YYYY-MM-DD: %v", err)
			}
			co, err := time.Parse("2006-01-02", input.CheckOutDate)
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
			RefID:        input.RefID,
			DisplayName:  label,
			Quantity:     input.Quantity,
			UnitPrice:    match.GetBasePrice() * int64(nights),
			Currency:     match.GetCurrency(),
			CheckInDate:  checkIn,
			CheckOutDate: checkOut,
		}, nil
	default:
		return nil, status.Error(codes.InvalidArgument, "unknown item kind")
	}
}

func (service *bookingService) cartView(ctx context.Context, userID string) (*CartView, error) {
	cart, err := service.carts.Get(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return &CartView{Cart: &domain.Cart{UserID: userID, Currency: service.currency}}, nil
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	items, err := service.carts.ListItems(ctx, userID)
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
		if promo, err := service.promos.Get(ctx, cart.PromoCode); err == nil {
			view.Promo = promo
			view.Discount = min64(promo.DiscountAmount, view.Subtotal)
		}
	}
	view.Total = view.Subtotal - view.Discount
	if view.Total < 0 {
		view.Total = 0
	}
	return view, nil
}

func (service *bookingService) invalidateCart(userID string) {
	_ = service.cache.Delete("booking:cart:" + userID)
}

func min64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}
