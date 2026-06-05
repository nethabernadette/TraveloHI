package handler

import (
	"context"
	"time"

	"github.com/travelohi/services/booking/internal/domain"
	"github.com/travelohi/services/booking/internal/interceptor"
	commonpb "github.com/travelohi/services/booking/internal/pb/common"
	pb "github.com/travelohi/services/booking/internal/pb/booking"
	"github.com/travelohi/services/booking/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type BookingHandler struct {
	pb.UnimplementedBookingServiceServer
	svc service.BookingService
}

func NewBookingHandler(svc service.BookingService) *BookingHandler { return &BookingHandler{svc: svc} }

func (h *BookingHandler) Ping(ctx context.Context, _ *commonpb.Empty) (*pb.PingResponse, error) {
	return &pb.PingResponse{Message: "pong from booking-service"}, nil
}

// ---------------------------------------------------------------------------
// Cart
// ---------------------------------------------------------------------------

func (h *BookingHandler) AddToCart(ctx context.Context, req *pb.AddToCartRequest) (*pb.Cart, error) {
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	view, err := h.svc.AddToCart(ctx, uid, service.AddInput{
		Kind:           itemKindToString(req.GetKind()),
		RefID:          req.GetRefId(),
		Quantity:       int(req.GetQuantity()),
		SeatID:         req.GetSeatId(),
		LuggageAddonID: req.GetLuggageAddonId(),
		CheckInDate:    req.GetCheckInDate(),
		CheckOutDate:   req.GetCheckOutDate(),
	})
	if err != nil {
		return nil, err
	}
	return cartViewToProto(view), nil
}

func (h *BookingHandler) GetCart(ctx context.Context, _ *commonpb.Empty) (*pb.Cart, error) {
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	view, err := h.svc.GetCart(ctx, uid)
	if err != nil {
		return nil, err
	}
	return cartViewToProto(view), nil
}

func (h *BookingHandler) UpdateCartItem(ctx context.Context, req *pb.UpdateCartItemRequest) (*pb.Cart, error) {
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	view, err := h.svc.UpdateCartItem(ctx, uid, req.GetItemId(), service.UpdateInput{
		Quantity:     int(req.GetQuantity()),
		CheckInDate:  req.GetCheckInDate(),
		CheckOutDate: req.GetCheckOutDate(),
	})
	if err != nil {
		return nil, err
	}
	return cartViewToProto(view), nil
}

func (h *BookingHandler) RemoveCartItem(ctx context.Context, req *pb.RemoveCartItemRequest) (*pb.Cart, error) {
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	view, err := h.svc.RemoveCartItem(ctx, uid, req.GetItemId())
	if err != nil {
		return nil, err
	}
	return cartViewToProto(view), nil
}

func (h *BookingHandler) ApplyPromo(ctx context.Context, req *pb.ApplyPromoRequest) (*pb.Cart, error) {
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	view, err := h.svc.ApplyPromo(ctx, uid, req.GetCode())
	if err != nil {
		return nil, err
	}
	return cartViewToProto(view), nil
}

// ---------------------------------------------------------------------------
// Promos
// ---------------------------------------------------------------------------

func (h *BookingHandler) ListPromoCodes(ctx context.Context, _ *commonpb.Empty) (*pb.ListPromoCodesResponse, error) {
	rows, err := h.svc.ListPromoCodes(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := &pb.ListPromoCodesResponse{}
	for i := range rows {
		out.Codes = append(out.Codes, promoToProto(&rows[i]))
	}
	return out, nil
}

// CreatePromoCode is admin-only; admin-service forwards a JWT with role=admin.
// The role check lives here so a stolen user-JWT can't escalate.
func (h *BookingHandler) CreatePromoCode(ctx context.Context, req *pb.CreatePromoCodeRequest) (*pb.PromoCode, error) {
	role, _ := interceptor.RoleFrom(ctx)
	if role != "admin" {
		return nil, status.Error(codes.PermissionDenied, "admin role required")
	}
	var expires *time.Time
	if req.GetExpiresAt() > 0 {
		t := time.Unix(req.GetExpiresAt(), 0).UTC()
		expires = &t
	}
	p := &domain.PromoCode{
		Code:           req.GetCode(),
		DiscountAmount: req.GetDiscountAmount(),
		Currency:       req.GetCurrency(),
		ExpiresAt:      expires,
		MaxRedemptions: int(req.GetMaxRedemptions()),
	}
	if err := h.svc.CreatePromoCode(ctx, p); err != nil {
		return nil, err
	}
	return promoToProto(p), nil
}

// UpdatePromoCode adjusts a live promo's discount / expiry / cap. Same admin
// gate as Create; the code is the primary key so we look it up first.
func (h *BookingHandler) UpdatePromoCode(ctx context.Context, req *pb.UpdatePromoCodeRequest) (*pb.PromoCode, error) {
	role, _ := interceptor.RoleFrom(ctx)
	if role != "admin" {
		return nil, status.Error(codes.PermissionDenied, "admin role required")
	}
	var expires *time.Time
	if req.GetExpiresAt() > 0 {
		t := time.Unix(req.GetExpiresAt(), 0).UTC()
		expires = &t
	}
	p, err := h.svc.UpdatePromoCode(ctx, req.GetCode(), req.GetDiscountAmount(), expires, int(req.GetMaxRedemptions()))
	if err != nil {
		return nil, err
	}
	return promoToProto(p), nil
}

// ---------------------------------------------------------------------------
// Checkout / history
// ---------------------------------------------------------------------------

func (h *BookingHandler) Checkout(ctx context.Context, req *pb.CheckoutRequest) (*pb.Order, error) {
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	pm := paymentMethodToString(req.GetPaymentMethod())
	if pm == "" {
		return nil, status.Error(codes.InvalidArgument, "payment_method required")
	}
	o, items, err := h.svc.Checkout(ctx, service.CheckoutInput{
		UserID:          uid,
		PaymentMethod:   pm,
		IdempotencyKey:  req.GetIdempotencyKey(),
		PaymentMethodID: req.GetPaymentMethodId(),
	})
	if err != nil {
		return nil, err
	}
	return orderToProto(o, items), nil
}

func (h *BookingHandler) GetOrders(ctx context.Context, req *pb.GetOrdersRequest) (*pb.OrdersPage, error) {
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	page := int(req.GetPage())
	pageSize := int(req.GetPageSize())
	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = 20
	}
	rows, total, err := h.svc.GetOrders(ctx, uid, page, pageSize)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	// Attach each order's line items so the client can show them and filter
	// flights vs hotels. Without this the list returned orders with empty
	// items, which made the My Tickets Flights/Hotels filters show nothing.
	orderIDs := make([]string, len(rows))
	for i := range rows {
		orderIDs[i] = rows[i].ID
	}
	itemsByOrder, err := h.svc.GetOrderItems(ctx, orderIDs)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := &pb.OrdersPage{Page: int32(page), PageSize: int32(pageSize), Total: int32(total)}
	for i := range rows {
		out.Orders = append(out.Orders, orderToProto(&rows[i], itemsByOrder[rows[i].ID]))
	}
	return out, nil
}

func (h *BookingHandler) GetOrder(ctx context.Context, req *pb.GetOrderRequest) (*pb.Order, error) {
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	o, items, err := h.svc.GetOrder(ctx, uid, req.GetId())
	if err != nil {
		return nil, err
	}
	return orderToProto(o, items), nil
}

// ---------------------------------------------------------------------------
// glue
// ---------------------------------------------------------------------------

func cartViewToProto(v *service.CartView) *pb.Cart {
	out := &pb.Cart{
		UserId:          v.Cart.UserID,
		PromoCode:       v.Cart.PromoCode,
		Discount:        v.Discount,
		Subtotal:        v.Subtotal,
		Total:           v.Total,
		Currency:        v.Cart.Currency,
		HasExpiredItems: v.HasExpiredItems,
	}
	for i := range v.Items {
		it := &v.Items[i]
		exp := int64(0)
		if it.ExpiresAt != nil {
			exp = it.ExpiresAt.Unix()
		}
		checkIn := ""
		if it.CheckInDate != nil {
			checkIn = it.CheckInDate.Format("2006-01-02")
		}
		checkOut := ""
		if it.CheckOutDate != nil {
			checkOut = it.CheckOutDate.Format("2006-01-02")
		}
		out.Items = append(out.Items, &pb.CartItem{
			Id:            it.ID,
			Kind:          kindFromString(it.Kind),
			RefId:         it.RefID,
			DisplayName:   it.DisplayName,
			Quantity:      int32(it.Quantity),
			UnitPrice:     it.UnitPrice,
			Currency:      it.Currency,
			ExpiresAt:     exp,
			AddedAt:       it.CreatedAt.Unix(),
			CheckInDate:   checkIn,
			CheckOutDate:  checkOut,
		})
	}
	return out
}

func promoToProto(p *domain.PromoCode) *pb.PromoCode {
	exp := int64(0)
	if p.ExpiresAt != nil {
		exp = p.ExpiresAt.Unix()
	}
	return &pb.PromoCode{
		Code: p.Code, DiscountAmount: p.DiscountAmount, Currency: p.Currency,
		ExpiresAt: exp, MaxRedemptions: int32(p.MaxRedemptions), RedeemedCount: int32(p.RedeemedCount),
	}
}

func orderToProto(o *domain.Order, items []domain.OrderItem) *pb.Order {
	out := &pb.Order{
		Id: o.ID, UserId: o.UserID,
		Status:        orderStatusToProto(o.Status),
		PaymentMethod: paymentMethodToProto(o.PaymentMethod),
		PromoCode:     o.PromoCode,
		Discount:      o.Discount,
		Subtotal:      o.Subtotal,
		Total:         o.Total,
		Currency:      o.Currency,
		CreatedAt:     o.CreatedAt.Unix(),
	}
	if o.ReservationDate != nil {
		out.ReservationDate = o.ReservationDate.Unix()
	}
	for i := range items {
		it := &items[i]
		out.Items = append(out.Items, &pb.OrderItem{
			Id: it.ID, Kind: kindFromString(it.Kind), RefId: it.RefID,
			DisplayName: it.DisplayName, Quantity: int32(it.Quantity), UnitPrice: it.UnitPrice,
		})
	}
	return out
}

func itemKindToString(k pb.ItemKind) string {
	switch k {
	case pb.ItemKind_FLIGHT_ITEM:
		return "FLIGHT"
	case pb.ItemKind_HOTEL_ITEM:
		return "HOTEL"
	default:
		return ""
	}
}

func kindFromString(s string) pb.ItemKind {
	switch s {
	case "FLIGHT":
		return pb.ItemKind_FLIGHT_ITEM
	case "HOTEL":
		return pb.ItemKind_HOTEL_ITEM
	default:
		return pb.ItemKind_ITEM_KIND_UNSPECIFIED
	}
}

func paymentMethodToString(p pb.PaymentMethod) string {
	switch p {
	case pb.PaymentMethod_WALLET:
		return "WALLET"
	case pb.PaymentMethod_CARD:
		return "CARD"
	default:
		return ""
	}
}

func paymentMethodToProto(s string) pb.PaymentMethod {
	switch s {
	case "WALLET":
		return pb.PaymentMethod_WALLET
	case "CARD":
		return pb.PaymentMethod_CARD
	default:
		return pb.PaymentMethod_PAYMENT_METHOD_UNSPECIFIED
	}
}

func orderStatusToProto(s string) pb.OrderStatus {
	switch s {
	case "PENDING":
		return pb.OrderStatus_PENDING
	case "CONFIRMED":
		return pb.OrderStatus_CONFIRMED
	case "EXPIRED":
		return pb.OrderStatus_EXPIRED
	case "CANCELLED":
		return pb.OrderStatus_CANCELLED
	default:
		return pb.OrderStatus_ORDER_STATUS_UNSPECIFIED
	}
}
