package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/travelohi/backend/services/admin/internal/domain"
	"github.com/travelohi/backend/services/admin/internal/interceptor"
	pb "github.com/travelohi/backend/services/admin/internal/pb/admin"
	authpb "github.com/travelohi/backend/services/admin/internal/pb/auth"
	bookingpb "github.com/travelohi/backend/services/admin/internal/pb/booking"
	commonpb "github.com/travelohi/backend/services/admin/internal/pb/common"
	emailpb "github.com/travelohi/backend/services/admin/internal/pb/email"
	flightpb "github.com/travelohi/backend/services/admin/internal/pb/flight"
	hotelpb "github.com/travelohi/backend/services/admin/internal/pb/hotel"
	"github.com/travelohi/backend/services/admin/internal/repository"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AdminHandler struct {
	pb.UnimplementedAdminServiceServer
	audit   repository.AuditRepository
	auth    authpb.AuthServiceClient
	booking bookingpb.BookingServiceClient
	email   emailpb.EmailServiceClient
	flight  flightpb.FlightServiceClient
	hotel   hotelpb.HotelServiceClient
	logger  *slog.Logger
}

type Dependencies struct {
	Audit   repository.AuditRepository
	Auth    authpb.AuthServiceClient
	Booking bookingpb.BookingServiceClient
	Email   emailpb.EmailServiceClient
	Flight  flightpb.FlightServiceClient
	Hotel   hotelpb.HotelServiceClient
	Logger  *slog.Logger
}

func NewAdminHandler(deps Dependencies) *AdminHandler {
	return &AdminHandler{audit: deps.Audit, auth: deps.Auth, booking: deps.Booking, email: deps.Email, flight: deps.Flight, hotel: deps.Hotel, logger: deps.Logger}
}

func (handler *AdminHandler) Ping(ctx context.Context, _ *commonpb.Empty) (*pb.PingResponse, error) {
	return &pb.PingResponse{Message: "pong from admin-service"}, nil
}

func (handler *AdminHandler) ListUsers(ctx context.Context, req *pb.ListUsersRequest) (*pb.ListUsersResponse, error) {
	res, err := handler.auth.ListUsers(interceptor.Forward(ctx), &authpb.ListUsersRequest{
		Page:           req.GetPage(),
		PageSize:       req.GetPageSize(),
		EmailContains:  req.GetEmailContains(),
	})
	if err != nil {
		return nil, err
	}
	out := &pb.ListUsersResponse{Page: res.GetPage(), PageSize: res.GetPageSize(), Total: res.GetTotal()}
	for _, user := range res.GetUsers() {
		out.Users = append(out.Users, &pb.AdminUser{
			UserId:    user.GetUserId(),
			Email:     user.GetEmail(),
			Role:      user.GetRole(),
			IsBanned:  user.GetIsBanned(),
			CreatedAt: user.GetCreatedAt(),
		})
	}
	return out, nil
}

func (handler *AdminHandler) BanUser(ctx context.Context, req *pb.BanUserRequest) (*commonpb.Empty, error) {
	if _, err := handler.auth.BanUser(interceptor.Forward(ctx), &authpb.BanUserRequest{UserId: req.GetUserId(), Reason: req.GetReason()}); err != nil {
		return nil, err
	}
	handler.recordAudit(ctx, "BAN_USER", req.GetUserId(), map[string]any{"reason": req.GetReason()})
	return &commonpb.Empty{}, nil
}

func (handler *AdminHandler) UnbanUser(ctx context.Context, req *pb.UnbanUserRequest) (*commonpb.Empty, error) {
	if _, err := handler.auth.UnbanUser(interceptor.Forward(ctx), &authpb.UnbanUserRequest{UserId: req.GetUserId()}); err != nil {
		return nil, err
	}
	handler.recordAudit(ctx, "UNBAN_USER", req.GetUserId(), nil)
	return &commonpb.Empty{}, nil
}

func (handler *AdminHandler) ListPromoCodes(ctx context.Context, _ *commonpb.Empty) (*pb.ListPromoCodesResponse, error) {
	res, err := handler.booking.ListPromoCodes(interceptor.Forward(ctx), &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	out := &pb.ListPromoCodesResponse{}
	for _, p := range res.GetCodes() {
		out.Codes = append(out.Codes, &pb.PromoCode{
			Code:           p.GetCode(),
			DiscountAmount: p.GetDiscountAmount(),
			Currency:       p.GetCurrency(),
			ExpiresAt:      p.GetExpiresAt(),
			MaxRedemptions: p.GetMaxRedemptions(),
			RedeemedCount:  p.GetRedeemedCount(),
		})
	}
	return out, nil
}

func (handler *AdminHandler) InsertPromoCode(ctx context.Context, req *pb.InsertPromoCodeRequest) (*pb.PromoCode, error) {
	res, err := handler.booking.CreatePromoCode(interceptor.Forward(ctx), &bookingpb.CreatePromoCodeRequest{
		Code:           req.GetCode(),
		DiscountAmount: req.GetDiscountAmount(),
		Currency:       req.GetCurrency(),
		ExpiresAt:      req.GetExpiresAt(),
		MaxRedemptions: req.GetMaxRedemptions(),
	})
	if err != nil {
		return nil, err
	}
	handler.recordAudit(ctx, "INSERT_PROMO", res.GetCode(), map[string]any{
		"discount_amount": res.GetDiscountAmount(),
		"max_redemptions": res.GetMaxRedemptions(),
	})
	return &pb.PromoCode{
		Code: res.GetCode(), DiscountAmount: res.GetDiscountAmount(), Currency: res.GetCurrency(),
		ExpiresAt: res.GetExpiresAt(), MaxRedemptions: res.GetMaxRedemptions(), RedeemedCount: res.GetRedeemedCount(),
	}, nil
}

func (handler *AdminHandler) UpdatePromoCode(ctx context.Context, req *pb.UpdatePromoCodeRequest) (*pb.PromoCode, error) {
	res, err := handler.booking.UpdatePromoCode(interceptor.Forward(ctx), &bookingpb.UpdatePromoCodeRequest{
		Code:           req.GetCode(),
		DiscountAmount: req.GetDiscountAmount(),
		ExpiresAt:      req.GetExpiresAt(),
		MaxRedemptions: req.GetMaxRedemptions(),
	})
	if err != nil {
		return nil, err
	}
	handler.recordAudit(ctx, "UPDATE_PROMO", res.GetCode(), map[string]any{
		"discount_amount": res.GetDiscountAmount(),
		"max_redemptions": res.GetMaxRedemptions(),
	})
	return &pb.PromoCode{
		Code: res.GetCode(), DiscountAmount: res.GetDiscountAmount(), Currency: res.GetCurrency(),
		ExpiresAt: res.GetExpiresAt(), MaxRedemptions: res.GetMaxRedemptions(), RedeemedCount: res.GetRedeemedCount(),
	}, nil
}

func (handler *AdminHandler) InsertHotel(ctx context.Context, req *pb.InsertHotelRequest) (*pb.InsertHotelResponse, error) {
	if handler.hotel == nil {
		return nil, status.Error(codes.Unavailable, "hotel-service unreachable")
	}
	res, err := handler.hotel.InsertHotel(interceptor.Forward(ctx), &hotelpb.InsertHotelRequest{
		Name:              req.GetName(),
		City:              req.GetCity(),
		Country:           req.GetCountry(),
		Description:       req.GetDescription(),
		StarRating:        req.GetStarRating(),
		Images:            req.GetImages(),
		ImageData:         req.GetImageData(),
		ImageContentTypes: req.GetImageContentTypes(),
		FacilityIds:       req.GetFacilityIds(),
	})
	if err != nil {
		return nil, err
	}
	handler.recordAudit(ctx, "INSERT_HOTEL", res.GetId(), map[string]any{
		"name": res.GetName(), "city": res.GetCity(), "star_rating": res.GetStarRating(),
	})
	return &pb.InsertHotelResponse{HotelId: res.GetId(), Name: res.GetName()}, nil
}

func (handler *AdminHandler) InsertAirline(ctx context.Context, req *pb.InsertAirlineRequest) (*pb.InsertAirlineResponse, error) {
	if handler.flight == nil {
		return nil, status.Error(codes.Unavailable, "flight-service unreachable")
	}
	res, err := handler.flight.InsertAirline(interceptor.Forward(ctx), &flightpb.InsertAirlineRequest{
		Code:            req.GetCode(),
		Name:            req.GetName(),
		LogoUrl:         req.GetLogoUrl(),
		LogoData:        req.GetLogoData(),
		LogoContentType: req.GetLogoContentType(),
	})
	if err != nil {
		return nil, err
	}
	handler.recordAudit(ctx, "INSERT_AIRLINE", res.GetId(), map[string]any{
		"code": res.GetCode(), "name": res.GetName(),
	})
	return &pb.InsertAirlineResponse{AirlineId: res.GetId(), Code: res.GetCode()}, nil
}

func (handler *AdminHandler) SendNewsletter(ctx context.Context, req *pb.SendNewsletterRequest) (*pb.SendNewsletterResponse, error) {
	if req.GetSubject() == "" || req.GetBodyHtml() == "" {
		return nil, status.Error(codes.InvalidArgument, "subject and body_html required")
	}
	if handler.email == nil {
		return nil, status.Error(codes.Unavailable, "email-service unreachable")
	}

	page := int32(1)
	const batchSize = 200
	var sent, failed int32

	for {
		users, err := handler.auth.ListUsers(interceptor.Forward(ctx), &authpb.ListUsersRequest{Page: page, PageSize: batchSize})
		if err != nil {
			return nil, fmt.Errorf("listing users: %w", err)
		}
		if len(users.GetUsers()) == 0 {
			break
		}
		for _, u := range users.GetUsers() {
			if u.GetIsBanned() {
				continue
			}
			if _, err := handler.email.SendNewsletter(ctx, &emailpb.SendNewsletterRequest{
				ToEmail:  u.GetEmail(),
				Subject:  req.GetSubject(),
				BodyHtml: req.GetBodyHtml(),
			}); err != nil {
				handler.logger.Warn("newsletter send failed", "to", u.GetEmail(), "err", err)
				failed++
				continue
			}
			sent++
		}
		page++
		if int(page-1)*batchSize >= int(users.GetTotal()) {
			break
		}
	}

	handler.recordAudit(ctx, "SEND_NEWSLETTER", req.GetSubject(), map[string]any{"sent": sent, "failed": failed})
	return &pb.SendNewsletterResponse{SentCount: sent, FailedCount: failed}, nil
}

func (handler *AdminHandler) GetAuditLog(ctx context.Context, req *pb.GetAuditLogRequest) (*pb.AuditLogPage, error) {
	rows, total, err := handler.audit.List(ctx, int(req.GetPage()), int(req.GetPageSize()))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	page := req.GetPage()
	pageSize := req.GetPageSize()
	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = 50
	}
	out := &pb.AuditLogPage{Page: page, PageSize: pageSize, Total: int32(total)}
	for i := range rows {
		row := &rows[i]
		out.Entries = append(out.Entries, &pb.AuditLogEntry{
			Id:           row.ID,
			AdminUserId:  row.AdminUserID,
			Action:       row.Action,
			Target:       row.Target,
			MetadataJson: row.MetadataJSON,
			CreatedAt:    row.CreatedAt.Unix(),
		})
	}
	return out, nil
}

func (handler *AdminHandler) recordAudit(ctx context.Context, action, target string, meta map[string]any) {
	adminID, _ := interceptor.UserIDFrom(ctx)
	var metaJSON string
	if meta != nil {
		if b, err := json.Marshal(meta); err == nil {
			metaJSON = string(b)
		}
	}
	if err := handler.audit.Insert(ctx, &domain.AuditLog{
		AdminUserID:  adminID,
		Action:       action,
		Target:       target,
		MetadataJSON: metaJSON,
	}); err != nil {
		handler.logger.Warn("audit insert failed", "action", action, "err", err)
	}
}
