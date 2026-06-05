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
	// userCli loads reviewer identity (name + avatar) to attach to NON-anonymous
	// reviews. Optional: when nil or unreachable, reviews still render with a
	// safe fallback label and no avatar (never blocks listing reviews).
	userCli userpb.UserServiceClient
	// bookingCli verifies a review is tied to the caller's own paid + completed
	// hotel booking (GetOrder is user-scoped on booking-service).
	bookingCli bookingpb.BookingServiceClient
}

func NewHotelHandler(svc service.HotelService, userCli userpb.UserServiceClient, bookingCli bookingpb.BookingServiceClient) *HotelHandler {
	return &HotelHandler{svc: svc, userCli: userCli, bookingCli: bookingCli}
}

// forwardAuth copies the incoming Authorization metadata onto an outgoing
// context so a downstream user-scoped RPC (booking GetOrder) authenticates as
// the same caller — this is what proves the booking belongs to the reviewer.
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
	// The proto's `city` field is repurposed for the global navbar search:
	// callers pass the raw query string (e.g. "Gading Serpong", "Bali") and
	// the repo fuzzy-matches across name/city/country/description. Explicit
	// "narrow to this exact city" callers (admin tools, deep links) should
	// switch to the new query-string-based City handling on a follow-up.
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
	// Load reviewer identity for the NON-anonymous reviews in this page, so each
	// card can show the real name + avatar. Anonymous reviews are never looked
	// up (their UserID is already stripped by the service layer).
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
	// 1) Only NORMAL users can write reviews — never admins.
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
	// 2) Load the order from booking-service AS THE CALLER (bearer forwarded).
	//    GetOrder is user-scoped, so a foreign order returns an error → this is
	//    also the ownership check (no spoofing someone else's booking).
	order, err := h.bookingCli.GetOrder(forwardAuth(ctx), &bookingpb.GetOrderRequest{Id: orderID})
	if err != nil {
		return nil, status.Error(codes.PermissionDenied, "no matching booking found for this review")
	}
	// 3) Must be PAID (CONFIRMED) ...
	if order.GetStatus() != bookingpb.OrderStatus_CONFIRMED {
		return nil, status.Error(codes.FailedPrecondition, "you can only review a paid booking")
	}
	// 4) ... and COMPLETED/expired (reservation/check-out date in the past).
	resv := order.GetReservationDate()
	if resv <= 0 || resv >= time.Now().Unix() {
		return nil, status.Error(codes.FailedPrecondition, "you can only review a completed stay (after check-out)")
	}
	// 5) The reviewed item must be a HOTEL item of this order; derive the
	//    AUTHORITATIVE hotel id from its ref_id ("<hotel_id>:<room_type_id>") —
	//    the client-supplied hotel_id is ignored to prevent spoofing.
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
	// 6) Persist — the service also rejects a duplicate (one review per item).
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
	// Enrich the freshly-created review so the client can show the reviewer's
	// name + avatar immediately (the page prepends this without a refetch). For
	// anonymous reviews loadReviewerProfiles returns nothing and the mapper uses
	// the generic label.
	profiles := h.loadReviewerProfiles(ctx, []domain.Review{*rev})
	return reviewToProto(rev, profiles), nil
}

// InsertHotel is admin-only — the AuthInterceptor + role check at the
// admin-service entrypoint plus the bearer forward let us re-validate the role
// at this call. We trust admin-service to have already gated; this handler is
// the catalog-side concrete insert.
func (h *HotelHandler) InsertHotel(ctx context.Context, req *pb.InsertHotelRequest) (*pb.Hotel, error) {
	role, _ := interceptor.RoleFrom(ctx)
	if role != "admin" {
		return nil, status.Error(codes.PermissionDenied, "admin role required")
	}
	// Pair image_data[i] with image_content_types[i]. We don't error on a
	// length mismatch — extra data without a content type defaults to JPEG
	// in the service layer, and extra content types without data are ignored.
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

// ---------------------------------------------------------------------------
// proto<->domain glue
// ---------------------------------------------------------------------------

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
		// Prefer the bytea payload (admin upload) — rebuilt as a data URL so
		// the frontend can render it inline without an extra fetch. Fall
		// back to the legacy URL column (seed data / external images).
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

// splitFacilities turns the comma-separated room_facilities column into a
// trimmed, non-empty list for the wire.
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

// reviewToProto strips user_id and emits an "Anonymous" author label when the
// review was submitted anonymously, so consumers never see who wrote it.
// loadReviewerProfiles fetches public identity (name + avatar) for the
// NON-anonymous reviews in the slice, keyed by user id. Best-effort: anonymous
// rows are skipped, and any failure (client nil/unreachable) yields an empty
// map so reviews still list with a fallback label. Never returns an error.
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
		return out // graceful: render with fallback label, no avatar
	}
	for _, u := range resp.GetUsers() {
		out[u.GetUserId()] = u
	}
	return out
}

// reviewToProto maps a stored review to the wire shape. Anonymity is enforced
// here: an anonymous review NEVER carries the user id, real name, or avatar —
// only the generic "Anonymous User" label. A non-anonymous review shows the
// reviewer's real name + avatar when their profile was loaded.
func reviewToProto(r *domain.Review, profiles map[string]*userpb.UserInfo) *pb.Review {
	out := &pb.Review{
		Id:                r.ID,
		HotelId:           r.HotelID,
		OrderItemId:       r.OrderItemID, // opaque UUID; used to mark "already reviewed"
		Anonymous:         r.Anonymous,
		RatingCleanliness: int32(r.RatingCleanliness),
		RatingComfort:     int32(r.RatingComfort),
		RatingLocation:    int32(r.RatingLocation),
		RatingService:     int32(r.RatingService),
		Comment:           r.Comment,
		CreatedAt:         r.CreatedAt.Unix(),
	}
	if r.Anonymous {
		// Hide all identity. No user id, no name, no avatar.
		out.AuthorLabel = "Anonymous User"
		return out
	}
	out.UserId = r.UserID
	if u := profiles[r.UserID]; u != nil {
		out.AuthorLabel = reviewerDisplayName(u)
		out.AuthorAvatarUrl = buildAvatarDataURL(u.GetAvatarData(), u.GetAvatarContentType())
	} else {
		// Profile unavailable — show a neutral label, no avatar.
		out.AuthorLabel = "TraveloHI Guest"
	}
	return out
}

// reviewerDisplayName derives the name shown next to a review: full name when
// present, else the email's local part, else a neutral fallback.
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

// buildAvatarDataURL turns bytea avatar bytes + MIME into a directly-renderable
// data URL. Empty string when there is no avatar (frontend shows a default).
// Mirrors the chat-service helper of the same shape.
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

// round1 rounds to one decimal place; cheaper than math.Round for this scale.
func round1(v float64) float64 {
	if v == 0 {
		return 0
	}
	return float64(int(v*10+0.5)) / 10
}
