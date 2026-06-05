package handler

import (
	"context"
	"encoding/base64"
	"errors"

	"github.com/travelohi/services/flight/internal/domain"
	"github.com/travelohi/services/flight/internal/interceptor"
	commonpb "github.com/travelohi/services/flight/internal/pb/common"
	pb "github.com/travelohi/services/flight/internal/pb/flight"
	"github.com/travelohi/services/flight/internal/repository"
	"github.com/travelohi/services/flight/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func roleFromCtx(ctx context.Context) (string, bool) {
	return interceptor.RoleFrom(ctx)
}

type FlightHandler struct {
	pb.UnimplementedFlightServiceServer
	svc service.FlightService
}

func NewFlightHandler(svc service.FlightService) *FlightHandler {
	return &FlightHandler{svc: svc}
}

func (h *FlightHandler) Ping(ctx context.Context, _ *commonpb.Empty) (*pb.PingResponse, error) {
	return &pb.PingResponse{Message: "pong from flight-service"}, nil
}

func (h *FlightHandler) Search(ctx context.Context, req *pb.SearchRequest) (*pb.SearchResponse, error) {
	maxTransits := int(req.GetMaxTransits())
	if req.GetMaxTransits() == 0 {
		maxTransits = -1 // 0 means "no cap" from a client that didn't set it
	}
	flights, avail, total, err := h.svc.Search(ctx, repository.SearchQuery{
		OriginCode:      req.GetOriginCode(),
		DestinationCode: req.GetDestinationCode(),
		DepartureDate:   req.GetDepartureDate(),
		MaxTransits:     maxTransits,
		MinPrice:        req.GetMinPrice(),
		MaxPrice:        req.GetMaxPrice(),
		Sort:            sortToString(req.GetSort()),
		Page:            int(req.GetPage()),
		PageSize:        int(req.GetPageSize()),
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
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
	for i := range flights {
		out.Flights = append(out.Flights, flightToProto(&flights[i], avail[i]))
	}
	return out, nil
}

func (h *FlightHandler) GetFlight(ctx context.Context, req *pb.GetFlightRequest) (*pb.Flight, error) {
	f, avail, err := h.svc.GetFlight(ctx, req.GetId())
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "flight not found")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	return flightToProto(f, avail), nil
}

func (h *FlightHandler) GetSeatMap(ctx context.Context, req *pb.GetSeatMapRequest) (*pb.SeatMap, error) {
	seats, err := h.svc.GetSeatMap(ctx, req.GetFlightId())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	colSet := map[string]struct{}{}
	maxRow := int32(0)
	out := &pb.SeatMap{FlightId: req.GetFlightId()}
	for i := range seats {
		s := &seats[i]
		if int32(s.Row) > maxRow {
			maxRow = int32(s.Row)
		}
		colSet[s.Col] = struct{}{}
		out.Seats = append(out.Seats, &pb.Seat{
			Id:         s.ID,
			FlightId:   s.FlightID,
			Row:        int32(s.Row),
			Col:        s.Col,
			Class:      seatClassToProto(s.Class),
			PriceAddon: s.PriceAddon,
			IsTaken:    s.IsTaken,
		})
	}
	out.Rows = maxRow
	out.Cols = sortedCols(colSet)
	return out, nil
}

// InsertAirline is admin-only. The flight-service treats any caller with a
// bearer that auth-service signed as a valid token; the role check happens at
// the admin-service entrypoint. We re-check here for defense in depth.
func (h *FlightHandler) InsertAirline(ctx context.Context, req *pb.InsertAirlineRequest) (*pb.Airline, error) {
	role, _ := roleFromCtx(ctx)
	if role != "admin" {
		return nil, status.Error(codes.PermissionDenied, "admin role required")
	}
	if req.GetCode() == "" || req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "code and name are required")
	}
	a, err := h.svc.InsertAirline(ctx, service.InsertAirlineInput{
		Code:            req.GetCode(),
		Name:            req.GetName(),
		LogoURL:         req.GetLogoUrl(),
		LogoData:        req.GetLogoData(),
		LogoContentType: req.GetLogoContentType(),
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return airlineToProto(a), nil
}

func (h *FlightHandler) ListAirlines(ctx context.Context, _ *commonpb.Empty) (*pb.ListAirlinesResponse, error) {
	airlines, err := h.svc.ListAirlines(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := &pb.ListAirlinesResponse{}
	for i := range airlines {
		out.Airlines = append(out.Airlines, airlineToProto(&airlines[i]))
	}
	return out, nil
}

func (h *FlightHandler) ListAirports(ctx context.Context, _ *commonpb.Empty) (*pb.ListAirportsResponse, error) {
	airports, err := h.svc.ListAirports(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := &pb.ListAirportsResponse{}
	for i := range airports {
		out.Airports = append(out.Airports, airportToProto(&airports[i]))
	}
	return out, nil
}

func (h *FlightHandler) GetLuggageOptions(ctx context.Context, req *pb.GetLuggageOptionsRequest) (*pb.LuggageOptionsResponse, error) {
	opts, err := h.svc.GetLuggageOptions(ctx, req.GetFlightId())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := &pb.LuggageOptionsResponse{}
	for i := range opts {
		o := &opts[i]
		out.Options = append(out.Options, &pb.LuggageOption{
			Id:       o.ID,
			FlightId: o.FlightID,
			WeightKg: int32(o.WeightKG),
			Price:    o.Price,
			Currency: o.Currency,
		})
	}
	return out, nil
}

func (h *FlightHandler) GetPopularDestinations(ctx context.Context, req *pb.GetPopularDestinationsRequest) (*pb.PopularDestinationsResponse, error) {
	rows, err := h.svc.GetPopularDestinations(ctx, int(req.GetLimit()))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := &pb.PopularDestinationsResponse{}
	for i := range rows {
		r := &rows[i]
		out.Destinations = append(out.Destinations, &pb.PopularDestination{
			Airport: airportToProto(&r.Airport),
			Rank:    int32(r.Rank),
		})
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// glue
// ---------------------------------------------------------------------------

func flightToProto(f *domain.Flight, avail int) *pb.Flight {
	return &pb.Flight{
		Id:             f.ID,
		Airline:        airlineToProto(&f.Airline),
		FlightNumber:   f.FlightNumber,
		Origin:         airportToProto(&f.Origin),
		Destination:    airportToProto(&f.Dest),
		DepartureAt:    f.DepartureAt.Unix(),
		ArrivalAt:      f.ArrivalAt.Unix(),
		TransitCount:   int32(f.TransitCount),
		BasePrice:      f.BasePrice,
		Currency:       f.Currency,
		TotalSeats:     int32(f.TotalSeats),
		AvailableSeats: int32(avail),
	}
}

func airlineToProto(a *domain.Airline) *pb.Airline {
	// Prefer the bytea payload (admin upload) and rebuild a `data:` URL —
	// the frontend just sets img.src=logoUrl and we don't need a separate
	// blob-fetch RPC. Fall back to the legacy LogoURL column for seed data.
	logo := a.LogoURL
	if len(a.LogoData) > 0 {
		ct := a.LogoContentType
		if ct == "" {
			ct = "image/png"
		}
		logo = "data:" + ct + ";base64," + base64.StdEncoding.EncodeToString(a.LogoData)
	}
	return &pb.Airline{Id: a.ID, Code: a.Code, Name: a.Name, LogoUrl: logo}
}

func airportToProto(a *domain.Airport) *pb.Airport {
	return &pb.Airport{Id: a.ID, Code: a.Code, Name: a.Name, City: a.City, Country: a.Country}
}

func seatClassToProto(c string) pb.SeatClass {
	switch c {
	case "ECONOMY":
		return pb.SeatClass_ECONOMY
	case "BUSINESS":
		return pb.SeatClass_BUSINESS
	case "FIRST":
		return pb.SeatClass_FIRST
	default:
		return pb.SeatClass_SEAT_CLASS_UNSPECIFIED
	}
}

func sortToString(s pb.FlightSort) string {
	switch s {
	case pb.FlightSort_PRICE_ASC:
		return "price_asc"
	case pb.FlightSort_PRICE_DESC:
		return "price_desc"
	case pb.FlightSort_DURATION_ASC:
		return "duration_asc"
	case pb.FlightSort_DURATION_DESC:
		return "duration_desc"
	case pb.FlightSort_TRANSITS_ASC:
		return "transits_asc"
	case pb.FlightSort_DEPART_ASC:
		return "depart_asc"
	default:
		return ""
	}
}

func sortedCols(set map[string]struct{}) []string {
	out := make([]string, 0, len(set))
	for c := range set {
		out = append(out, c)
	}
	// in-place insertion sort: column count is tiny (~6)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j-1] > out[j]; j-- {
			out[j-1], out[j] = out[j], out[j-1]
		}
	}
	return out
}
