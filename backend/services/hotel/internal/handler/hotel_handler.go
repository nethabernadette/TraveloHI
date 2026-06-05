package handler

import (
	"context"
	"encoding/base64"
	"strings"
	"time"

	"github.com/travelohi/services/hotel/internal/domain"
	"github.com/travelohi/services/hotel/internal/interceptor"
	bookingpb "github.com/travelohi/services/hotel/internal/pb/booking"
	commonpb "github.com/travelohi/services/hotel/internal/pb/common"
	pb "github.com/travelohi/services/hotel/internal/pb/hotel"
	userpb "github.com/travelohi/services/hotel/internal/pb/user"
	"github.com/travelohi/services/hotel/internal/repository"
	"github.com/travelohi/services/hotel/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type HotelHandler struct {
	pb.UnimplementedHotelServiceServer
	svc service.HotelService


	userCli userpb.UserServiceClient
	
	
	bookingCli bookingpb.BookingServiceClient
}

func NewHotelHandler(svc service.HotelService, userCli userpb.UserServiceClient, bookingCli bookingpb.BookingServiceClient) *HotelHandler {
	return &HotelHandler{svc: svc, userCli: userCli, bookingCli: bookingCli}
}


func forwardAuth(ctx context.Context) context.Context {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ctx
	}
	return metadata.NewOutgoingContext(ctx, md)
}

func (h *HotelHandler) Ping(ctx context.Context, _ *commonpb.Empty) (*pb.PingResponse, error) {
	return &pb.PingResponse{Message: "pong from hotel-service"}, nil
}

func (h *HotelHandler) Search(ctx context.Context, req *pb.SearchRequest) (*pb.SearchResponse, error) {


	views, total, err := h.svc.Search(ctx, repository.SearchQuery{
		Query:       req.GetCity(),
		FacilityIDs: req.GetFacilityIds(),
		MinStars:    int(req.GetMinStars()),
		Sort:        sortToString(req.GetSort()),
		Page:        int(req.GetPage()),
		PageSize:    int(req.GetPageSize()),
	})
	if err != nil {
		return nil, err
	}
	out := &pb.SearchResponse{
		Page:     req.GetPage(),
		PageSize: req.GetPageSize(),
		Total:    int32(total),
	}
	if out.Page == 0 {
		out.Page = 1
	}
	if out.PageSize == 0 {
		out.PageSize = 20
	}
	for i := range views {
		out.Hotels = append(out.Hotels, hotelViewToProto(&views[i]))
	}
	return out, nil
}

func (h *HotelHandler) GetHotel(ctx context.Context, req *pb.GetHotelRequest) (*pb.Hotel, error) {
	v, err := h.svc.GetHotel(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return hotelViewToProto(v), nil
}

func (h *HotelHandler) GetRooms(ctx context.Context, req *pb.GetRoomsRequest) (*pb.RoomsResponse, error) {
	rooms, err := h.svc.GetRooms(ctx, req.GetHotelId())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := &pb.RoomsResponse{}
	for i := range rooms {
		out.Rooms = append(out.Rooms, roomToProto(&rooms[i]))
	}
	return out, nil
}

func (h *HotelHandler) GetReviews(ctx context.Context, req *pb.GetReviewsRequest) (*pb.ReviewsResponse, error) {
	page := int(req.GetPage())
	pageSize := int(req.GetPageSize())
	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = 20
	}
	rows, total, err := h.svc.GetReviews(ctx, req.GetHotelId(), page, pageSize)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}


	profiles := h.loadReviewerProfiles(ctx, rows)
	out := &pb.ReviewsResponse{Page: int32(page), PageSize: int32(pageSize), Total: int32(total)}
	for i := range rows {
		out.Reviews = append(out.Reviews, reviewToProto(&rows[i], profiles))
	}
	return out, nil
}

func (h *HotelHandler) GetAvailability(ctx context.Context, req *pb.GetAvailabilityRequest) (*pb.AvailabilityResponse, error) {
	rows, err := h.svc.GetAvailability(ctx, req.GetHotelId(), req.GetFrom(), req.GetTo())
	if err != nil {
		return nil, err
	}
	out := &pb.AvailabilityResponse{}
	for _, r := range rows {
		out.Availabilities = append(out.Availabilities, &pb.Availability{
			RoomTypeId:     r.RoomTypeID,
			Date:           r.Date.Format("2006-01-02"),
			AvailableCount: int32(r.AvailableCount),
		})
	}
	return out, nil
}

func (h *HotelHandler) GetPopularHotels(ctx context.Context, req *pb.GetPopularHotelsRequest) (*pb.PopularHotelsResponse, error) {
	views, err := h.svc.GetPopularHotels(ctx, int(req.GetLimit()))
	if err != nil {
		return nil, err
	}
	out := &pb.PopularHotelsResponse{}
	for i := range views {
		out.Hotels = append(out.Hotels, hotelViewToProto(&views[i]))
	}
	return out, nil
}

func (h *HotelHandler) ListFacilities(ctx context.Context, _ *commonpb.Empty) (*pb.ListFacilitiesResponse, error) {
	facs, err := h.svc.ListFacilities(ctx)
	if err != nil {
		return nil, err
	}
	out := &pb.ListFacilitiesResponse{}
	for i := range facs {
		out.Facilities = append(out.Facilities, facilityToProto(&facs[i]))
	}
	return out, nil
}

func (h *HotelHandler) SubmitReview(ctx context.Context, req *pb.SubmitReviewRequest) (*pb.Review, error) {
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	
	if role, _ := interceptor.RoleFrom(ctx); role == "admin" {
		return nil, status.Error(codes.PermissionDenied, "admin accounts cannot submit customer reviews")
	}
	orderID, orderItemID := req.GetOrderId(), req.GetOrderItemId()
	if orderID == "" || orderItemID == "" {
		return nil, status.Error(codes.InvalidArgument, "order_id and order_item_id are required")
	}
	if h.bookingCli == nil {
		return nil, status.Error(codes.Unavailable, "booking-service unavailable")
	}


	order, err := h.bookingCli.GetOrder(forwardAuth(ctx), &bookingpb.GetOrderRequest{Id: orderID})
	if err != nil {
		return nil, status.Error(codes.PermissionDenied, "no matching booking found for this review")
	}
	
	if order.GetStatus() != bookingpb.OrderStatus_CONFIRMED {
		return nil, status.Error(codes.FailedPrecondition, "you can only review a paid booking")
	}
	
	resv := order.GetReservationDate()
	if resv <= 0 || resv >= time.Now().Unix() {
		return nil, status.Error(codes.FailedPrecondition, "you can only review a completed stay (after check-out)")
	}


	hotelID := ""
	for _, it := range order.GetItems() {
		if it.GetId() == orderItemID {
			if it.GetKind() != bookingpb.ItemKind_HOTEL_ITEM {
				return nil, status.Error(codes.FailedPrecondition, "only hotel bookings can be reviewed")
			}
			ref := it.GetRefId()
			if i := strings.IndexByte(ref, ':'); i >= 0 {
				hotelID = ref[:i]
			} else {
				hotelID = ref
			}
			break
		}
	}
	if hotelID == "" {
		return nil, status.Error(codes.NotFound, "order item not found in this booking")
	}
	
	rev, err := h.svc.SubmitReview(ctx, uid, service.SubmitReviewInput{
		HotelID:           hotelID,
		OrderItemID:       orderItemID,
		Anonymous:         req.GetAnonymous(),
		RatingCleanliness: int(req.GetRatingCleanliness()),
		RatingComfort:     int(req.GetRatingComfort()),
		RatingLocation:    int(req.GetRatingLocation()),
		RatingService:     int(req.GetRatingService()),
		Comment:           req.GetComment(),
	})
	if err != nil {
		return nil, err
	}


	profiles := h.loadReviewerProfiles(ctx, []domain.Review{*rev})
	return reviewToProto(rev, profiles), nil
}


func (h *HotelHandler) InsertHotel(ctx context.Context, req *pb.InsertHotelRequest) (*pb.Hotel, error) {
	role, _ := interceptor.RoleFrom(ctx)
	if role != "admin" {
		return nil, status.Error(codes.PermissionDenied, "admin role required")
	}


	blobs := make([]service.InsertImageBlob, 0, len(req.GetImageData()))
	cts := req.GetImageContentTypes()
	for i, b := range req.GetImageData() {
		var ct string
		if i < len(cts) {
			ct = cts[i]
		}
		blobs = append(blobs, service.InsertImageBlob{Data: b, ContentType: ct})
	}
	created, err := h.svc.InsertHotel(ctx, service.InsertHotelInput{
		Name:        req.GetName(),
		City:        req.GetCity(),
		Country:     req.GetCountry(),
		Description: req.GetDescription(),
		StarRating:  int(req.GetStarRating()),
		Images:      req.GetImages(),
		ImageBlobs:  blobs,
		FacilityIDs: req.GetFacilityIds(),
	})
	if err != nil {
		return nil, err
	}
	return hotelViewToProto(created), nil
}


func hotelViewToProto(v *service.HotelView) *pb.Hotel {
	h := v.Hotel
	out := &pb.Hotel{
		Id:             h.ID,
		Name:           h.Name,
		City:           h.City,
		Country:        h.Country,
		Address:        h.Address,
		Description:    h.Description,
		StarRating:     int32(h.StarRating),
		AvgCleanliness: round1(v.Cleanliness),
		AvgComfort:     round1(v.Comfort),
		AvgLocation:    round1(v.Location),
		AvgService:     round1(v.Service),
		ReviewCount:    int32(v.ReviewCount),
	}
	for _, img := range v.Images {


		if len(img.Data) > 0 {
			ct := img.ContentType
			if ct == "" {
				ct = "image/jpeg"
			}
			out.Images = append(out.Images, "data:"+ct+";base64,"+base64.StdEncoding.EncodeToString(img.Data))
			continue
		}
		if img.URL != "" {
			out.Images = append(out.Images, img.URL)
		}
	}
	for i := range v.Facilities {
		out.Facilities = append(out.Facilities, facilityToProto(&v.Facilities[i]))
	}
	return out
}

func facilityToProto(f *domain.Facility) *pb.Facility {
	return &pb.Facility{Id: f.ID, Name: f.Name, Icon: f.Icon}
}

func roomToProto(r *domain.RoomType) *pb.RoomType {
	return &pb.RoomType{
		Id:             r.ID,
		HotelId:        r.HotelID,
		Name:           r.Name,
		Capacity:       int32(r.Capacity),
		BasePrice:      r.BasePrice,
		Currency:       r.Currency,
		TotalRooms:     int32(r.TotalRooms),
		RoomFacilities: splitFacilities(r.RoomFacilities),
	}
}


func splitFacilities(csv string) []string {
	if csv == "" {
		return nil
	}
	parts := strings.Split(csv, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}


func (h *HotelHandler) loadReviewerProfiles(ctx context.Context, rows []domain.Review) map[string]*userpb.UserInfo {
	out := map[string]*userpb.UserInfo{}
	if h.userCli == nil {
		return out
	}
	seen := map[string]struct{}{}
	var ids []string
	for i := range rows {
		r := &rows[i]
		if r.Anonymous || r.UserID == "" {
			continue
		}
		if _, dup := seen[r.UserID]; dup {
			continue
		}
		seen[r.UserID] = struct{}{}
		ids = append(ids, r.UserID)
	}
	if len(ids) == 0 {
		return out
	}
	resp, err := h.userCli.GetPublicProfiles(ctx, &userpb.LookupUsersRequest{UserIds: ids})
	if err != nil || resp == nil {
		return out 
	}
	for _, u := range resp.GetUsers() {
		out[u.GetUserId()] = u
	}
	return out
}


func reviewToProto(r *domain.Review, profiles map[string]*userpb.UserInfo) *pb.Review {
	out := &pb.Review{
		Id:                r.ID,
		HotelId:           r.HotelID,
		OrderItemId:       r.OrderItemID, 
		Anonymous:         r.Anonymous,
		RatingCleanliness: int32(r.RatingCleanliness),
		RatingComfort:     int32(r.RatingComfort),
		RatingLocation:    int32(r.RatingLocation),
		RatingService:     int32(r.RatingService),
		Comment:           r.Comment,
		CreatedAt:         r.CreatedAt.Unix(),
	}
	if r.Anonymous {
		
		out.AuthorLabel = "Anonymous User"
		return out
	}
	out.UserId = r.UserID
	if u := profiles[r.UserID]; u != nil {
		out.AuthorLabel = reviewerDisplayName(u)
		out.AuthorAvatarUrl = buildAvatarDataURL(u.GetAvatarData(), u.GetAvatarContentType())
	} else {
		
		out.AuthorLabel = "TraveloHI Guest"
	}
	return out
}


func reviewerDisplayName(u *userpb.UserInfo) string {
	name := strings.TrimSpace(u.GetFirstName() + " " + u.GetLastName())
	if name != "" {
		return name
	}
	if email := u.GetEmail(); email != "" {
		if at := strings.IndexByte(email, '@'); at > 0 {
			return email[:at]
		}
		return email
	}
	return "TraveloHI Guest"
}


func buildAvatarDataURL(data []byte, contentType string) string {
	if len(data) == 0 || contentType == "" {
		return ""
	}
	return "data:" + contentType + ";base64," + base64.StdEncoding.EncodeToString(data)
}

func sortToString(s pb.HotelSort) string {
	switch s {
	case pb.HotelSort_RATING_DESC:
		return "rating_desc"
	case pb.HotelSort_PRICE_ASC:
		return "price_asc"
	case pb.HotelSort_PRICE_DESC:
		return "price_desc"
	case pb.HotelSort_ROOMS_DESC:
		return "rooms_desc"
	case pb.HotelSort_REVIEWS_DESC:
		return "reviews_desc"
	default:
		return ""
	}
}


func round1(v float64) float64 {
	if v == 0 {
		return 0
	}
	return float64(int(v*10+0.5)) / 10
}
