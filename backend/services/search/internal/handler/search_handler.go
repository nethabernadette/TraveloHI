package handler

import (
	"context"

	"github.com/travelohi/services/search/internal/interceptor"
	commonpb "github.com/travelohi/services/search/internal/pb/common"
	pb "github.com/travelohi/services/search/internal/pb/search"
	"github.com/travelohi/services/search/internal/service"
)

type SearchHandler struct {
	pb.UnimplementedSearchServiceServer
	svc service.SearchService
}

func NewSearchHandler(svc service.SearchService) *SearchHandler { return &SearchHandler{svc: svc} }

func (h *SearchHandler) Ping(ctx context.Context, _ *commonpb.Empty) (*pb.PingResponse, error) {
	return &pb.PingResponse{Message: "pong from search-service"}, nil
}

func (h *SearchHandler) Search(ctx context.Context, req *pb.SearchRequest) (*pb.SearchResponse, error) {
	res, err := h.svc.Search(ctx, service.SearchInput{
		Query:    req.GetQuery(),
		Kind:     kindFromProto(req.GetKind()),
		PageSize: int(req.GetPageSize()),
	})
	if err != nil {
		return nil, err
	}
	// Record the search asynchronously so the read path stays fast. Anonymous
	// users still contribute to popular-term counts; userID is empty in that case.
	uid, _ := interceptor.UserIDFrom(ctx)
	go func(q string, kind service.SearchKind, user string) {
		_ = h.svc.RecordSearch(context.Background(), user, q, kind)
	}(req.GetQuery(), kindFromProto(req.GetKind()), uid)

	out := &pb.SearchResponse{
		FlightTotal: int32(res.FlightTotal),
		HotelTotal:  int32(res.HotelTotal),
	}
	for _, f := range res.Flights {
		out.Flights = append(out.Flights, &pb.FlightHit{
			Id:            f.GetId(),
			AirlineCode:   f.GetAirline().GetCode(),
			FlightNumber:  f.GetFlightNumber(),
			OriginCode:    f.GetOrigin().GetCode(),
			DestinationCode: f.GetDestination().GetCode(),
			DepartureAt:   f.GetDepartureAt(),
			BasePrice:     f.GetBasePrice(),
			Currency:      f.GetCurrency(),
			TransitCount:  f.GetTransitCount(),
		})
	}
	for _, h := range res.Hotels {
		out.Hotels = append(out.Hotels, &pb.HotelHit{
			Id:         h.GetId(),
			Name:       h.GetName(),
			City:       h.GetCity(),
			Country:    h.GetCountry(),
			StarRating: h.GetStarRating(),
		})
	}
	return out, nil
}

func (h *SearchHandler) RecordSearch(ctx context.Context, req *pb.RecordSearchRequest) (*commonpb.Empty, error) {
	uid, _ := interceptor.UserIDFrom(ctx)
	_ = h.svc.RecordSearch(ctx, uid, req.GetQuery(), kindFromProto(req.GetKind()))
	return &commonpb.Empty{}, nil
}

func (h *SearchHandler) GetPopularSearches(ctx context.Context, req *pb.GetPopularSearchesRequest) (*pb.PopularSearchesResponse, error) {
	terms, err := h.svc.Popular(ctx, int(req.GetLimit()))
	if err != nil {
		return nil, err
	}
	out := &pb.PopularSearchesResponse{}
	for _, t := range terms {
		out.Terms = append(out.Terms, &pb.PopularTerm{Query: t.Query, Count: int32(t.Count)})
	}
	return out, nil
}

func (h *SearchHandler) GetUserHistory(ctx context.Context, req *pb.GetUserHistoryRequest) (*pb.UserHistoryResponse, error) {
	uid, _ := interceptor.UserIDFrom(ctx)
	rows, err := h.svc.UserHistory(ctx, uid, int(req.GetLimit()))
	if err != nil {
		return nil, err
	}
	out := &pb.UserHistoryResponse{}
	for _, e := range rows {
		out.Entries = append(out.Entries, &pb.UserHistoryEntry{
			Query:     e.Query,
			Kind:      kindToProto(service.SearchKind(e.Kind)),
			CreatedAt: e.CreatedAt.Unix(),
		})
	}
	return out, nil
}

func kindFromProto(k pb.SearchKind) service.SearchKind {
	switch k {
	case pb.SearchKind_FLIGHT:
		return service.KindFlight
	case pb.SearchKind_HOTEL:
		return service.KindHotel
	default:
		return service.KindAll
	}
}

func kindToProto(k service.SearchKind) pb.SearchKind {
	switch k {
	case service.KindFlight:
		return pb.SearchKind_FLIGHT
	case service.KindHotel:
		return pb.SearchKind_HOTEL
	default:
		return pb.SearchKind_ALL
	}
}
