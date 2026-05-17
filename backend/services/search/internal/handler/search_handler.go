package handler

import (
	"context"

	"github.com/travelohi/backend/services/search/internal/interceptor"
	commonpb "github.com/travelohi/backend/services/search/internal/pb/common"
	pb "github.com/travelohi/backend/services/search/internal/pb/search"
	"github.com/travelohi/backend/services/search/internal/service"
)

type SearchHandler struct {
	pb.UnimplementedSearchServiceServer
	svc service.SearchService
}

func NewSearchHandler(svc service.SearchService) *SearchHandler { return &SearchHandler{svc: svc} }

func (handler *SearchHandler) Ping(ctx context.Context, _ *commonpb.Empty) (*pb.PingResponse, error) {
	return &pb.PingResponse{Message: "pong from search-service"}, nil
}

func (handler *SearchHandler) Search(ctx context.Context, req *pb.SearchRequest) (*pb.SearchResponse, error) {
	res, err := handler.svc.Search(ctx, service.SearchInput{
		Query:    req.GetQuery(),
		Kind:     kindFromProto(req.GetKind()),
		PageSize: int(req.GetPageSize()),
	})
	if err != nil {
		return nil, err
	}
	uid, _ := interceptor.UserIDFrom(ctx)
	go func(query string, kind service.SearchKind, user string) {
		_ = handler.svc.RecordSearch(context.Background(), user, query, kind)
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

func (handler *SearchHandler) RecordSearch(ctx context.Context, req *pb.RecordSearchRequest) (*commonpb.Empty, error) {
	uid, _ := interceptor.UserIDFrom(ctx)
	_ = handler.svc.RecordSearch(ctx, uid, req.GetQuery(), kindFromProto(req.GetKind()))
	return &commonpb.Empty{}, nil
}

func (handler *SearchHandler) GetPopularSearches(ctx context.Context, req *pb.GetPopularSearchesRequest) (*pb.PopularSearchesResponse, error) {
	terms, err := handler.svc.Popular(ctx, int(req.GetLimit()))
	if err != nil {
		return nil, err
	}
	out := &pb.PopularSearchesResponse{}
	for _, terms := range terms {
		out.Terms = append(out.Terms, &pb.PopularTerm{Query: terms.Query, Count: int32(terms.Count)})
	}
	return out, nil
}

func (handler *SearchHandler) GetUserHistory(ctx context.Context, req *pb.GetUserHistoryRequest) (*pb.UserHistoryResponse, error) {
	uid, _ := interceptor.UserIDFrom(ctx)
	rows, err := handler.svc.UserHistory(ctx, uid, int(req.GetLimit()))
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

func kindFromProto(kind pb.SearchKind) service.SearchKind {
	switch kind {
	case pb.SearchKind_FLIGHT:
		return service.KindFlight
	case pb.SearchKind_HOTEL:
		return service.KindHotel
	default:
		return service.KindAll
	}
}

func kindToProto(kind service.SearchKind) pb.SearchKind {
	switch kind {
	case service.KindFlight:
		return pb.SearchKind_FLIGHT
	case service.KindHotel:
		return pb.SearchKind_HOTEL
	default:
		return pb.SearchKind_ALL
	}
}
