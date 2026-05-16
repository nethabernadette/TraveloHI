package handler

import (
	"context"
	"encoding/base64"

	"github.com/travelohi/backend/services/hotel/internal/domain"
	"github.com/travelohi/backend/services/hotel/internal/interceptor"
	commonpb "github.com/travelohi/backend/services/hotel/internal/pb/common"
	pb "github.com/travelohi/backend/services/hotel/internal/pb/hotel"
	"github.com/travelohi/backend/services/hotel/internal/repository"
	"github.com/travelohi/backend/services/hotel/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type HotelHandler struct {
	pb.UnimplementedHotelServiceServer
	svc service.HotelService
}

func NewHotelHandler(svc service.HotelService) *HotelHandler { return &HotelHandler{svc: svc} }

func (handler *HotelHandler) Ping(ctx context.Context, _ *commonpb.Empty) (*pb.PingResponse, error) {
	return &pb.PingResponse{Message: "pong from hotel-service"}, nil
}

func (handler *HotelHandler) Search(ctx context.Context, req *pb.SearchRequest) (*pb.SearchResponse, error) {
	views, total, err := handler.svc.Search(ctx, repository.SearchQuery{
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

func (handler *HotelHandler) GetHotel(ctx context.Context, req *pb.GetHotelRequest) (*pb.Hotel, error) {
	v, err := handler.svc.GetHotel(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return hotelViewToProto(v), nil
}

func (handler *HotelHandler) GetRooms(ctx context.Context, req *pb.GetRoomsRequest) (*pb.RoomsResponse, error) {
	rooms, err := handler.svc.GetRooms(ctx, req.GetHotelId())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := &pb.RoomsResponse{}
	for i := range rooms {
		out.Rooms = append(out.Rooms, roomToProto(&rooms[i]))
	}
	return out, nil
}

func (handler *HotelHandler) GetReviews(ctx context.Context, req *pb.GetReviewsRequest) (*pb.ReviewsResponse, error) {
	page := int(req.GetPage())
	pageSize := int(req.GetPageSize())
	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = 20
	}
	rows, total, err := handler.svc.GetReviews(ctx, req.GetHotelId(), page, pageSize)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := &pb.ReviewsResponse{Page: int32(page), PageSize: int32(pageSize), Total: int32(total)}
	for i := range rows {
		out.Reviews = append(out.Reviews, reviewToProto(&rows[i]))
	}
	return out, nil
}

func (handler *HotelHandler) GetAvailability(ctx context.Context, req *pb.GetAvailabilityRequest) (*pb.AvailabilityResponse, error) {
	rows, err := handler.svc.GetAvailability(ctx, req.GetHotelId(), req.GetFrom(), req.GetTo())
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

func (handler *HotelHandler) GetPopularHotels(ctx context.Context, req *pb.GetPopularHotelsRequest) (*pb.PopularHotelsResponse, error) {
	views, err := handler.svc.GetPopularHotels(ctx, int(req.GetLimit()))
	if err != nil {
		return nil, err
	}
	out := &pb.PopularHotelsResponse{}
	for i := range views {
		out.Hotels = append(out.Hotels, hotelViewToProto(&views[i]))
	}
	return out, nil
}

func (handler *HotelHandler) ListFacilities(ctx context.Context, _ *commonpb.Empty) (*pb.ListFacilitiesResponse, error) {
	facs, err := handler.svc.ListFacilities(ctx)
	if err != nil {
		return nil, err
	}
	out := &pb.ListFacilitiesResponse{}
	for i := range facs {
		out.Facilities = append(out.Facilities, facilityToProto(&facs[i]))
	}
	return out, nil
}

func (handler *HotelHandler) SubmitReview(ctx context.Context, req *pb.SubmitReviewRequest) (*pb.Review, error) {
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	rev, err := handler.svc.SubmitReview(ctx, uid, service.SubmitReviewInput{
		HotelID:           req.GetHotelId(),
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
	return reviewToProto(rev), nil
}

func (handler *HotelHandler) InsertHotel(ctx context.Context, req *pb.InsertHotelRequest) (*pb.Hotel, error) {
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
	created, err := handler.svc.InsertHotel(ctx, service.InsertHotelInput{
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

func hotelViewToProto(view *service.HotelView) *pb.Hotel {
	hotel := view.Hotel
	out := &pb.Hotel{
		Id:             hotel.ID,
		Name:           hotel.Name,
		City:           hotel.City,
		Country:        hotel.Country,
		Description:    hotel.Description,
		StarRating:     int32(hotel.StarRating),
		AvgCleanliness: round1(view.Cleanliness),
		AvgComfort:     round1(view.Comfort),
		AvgLocation:    round1(view.Location),
		AvgService:     round1(view.Service),
		ReviewCount:    int32(view.ReviewCount),
	}
	for _, img := range view.Images {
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
	for i := range view.Facilities {
		out.Facilities = append(out.Facilities, facilityToProto(&view.Facilities[i]))
	}
	return out
}

func facilityToProto(facil *domain.Facility) *pb.Facility {
	return &pb.Facility{Id: facil.ID, Name: facil.Name, Icon: facil.Icon}
}

func roomToProto(roomT *domain.RoomType) *pb.RoomType {
	return &pb.RoomType{
		Id:         roomT.ID,
		HotelId:    roomT.HotelID,
		Name:       roomT.Name,
		Capacity:   int32(roomT.Capacity),
		BasePrice:  roomT.BasePrice,
		Currency:   roomT.Currency,
		TotalRooms: int32(roomT.TotalRooms),
	}
}

func reviewToProto(review *domain.Review) *pb.Review {
	out := &pb.Review{
		Id:                review.ID,
		HotelId:           review.HotelID,
		Anonymous:         review.Anonymous,
		RatingCleanliness: int32(review.RatingCleanliness),
		RatingComfort:     int32(review.RatingComfort),
		RatingLocation:    int32(review.RatingLocation),
		RatingService:     int32(review.RatingService),
		Comment:           review.Comment,
		CreatedAt:         review.CreatedAt.Unix(),
	}
	if review.Anonymous {
		out.AuthorLabel = "Anonymous"
	} else {
		out.UserId = review.UserID
		out.AuthorLabel = "Guest"
	}
	return out
}

func sortToString(sort pb.HotelSort) string {
	switch sort {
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
