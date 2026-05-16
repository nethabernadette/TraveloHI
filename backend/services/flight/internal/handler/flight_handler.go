package handler

import (
	"context"
	"encoding/base64"
	"errors"

	"github.com/travelohi/backend/services/flight/internal/domain"
	"github.com/travelohi/backend/services/flight/internal/interceptor"
	commonpb "github.com/travelohi/backend/services/flight/internal/pb/common"
	pb "github.com/travelohi/backend/services/flight/internal/pb/flight"
	"github.com/travelohi/backend/services/flight/internal/repository"
	"github.com/travelohi/backend/services/flight/internal/service"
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

func (handler *FlightHandler) Ping(ctx context.Context, _ *commonpb.Empty) (*pb.PingResponse, error) {
	return &pb.PingResponse{Message: "pong from flight-service"}, nil
}

func (handler *FlightHandler) Search(ctx context.Context, req *pb.SearchRequest) (*pb.SearchResponse, error) {
	maxTransits := int(req.GetMaxTransits())
	if req.GetMaxTransits() == 0 {
		maxTransits = -1
	}
	flights, avail, total, err := handler.svc.Search(ctx, repository.SearchQuery{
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

func (handler *FlightHandler) GetFlight(ctx context.Context, req *pb.GetFlightRequest) (*pb.Flight, error) {
	flight, avail, err := handler.svc.GetFlight(ctx, req.GetId())
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "flight not found")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	return flightToProto(flight, avail), nil
}

func (handler *FlightHandler) GetSeatMap(ctx context.Context, req *pb.GetSeatMapRequest) (*pb.SeatMap, error) {
	seats, err := handler.svc.GetSeatMap(ctx, req.GetFlightId())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	colSet := map[string]struct{}{}
	maxRow := int32(0)
	out := &pb.SeatMap{FlightId: req.GetFlightId()}
	for i := range seats {
		seat := &seats[i]
		if int32(seat.Row) > maxRow {
			maxRow = int32(seat.Row)
		}
		colSet[seat.Col] = struct{}{}
		out.Seats = append(out.Seats, &pb.Seat{
			Id:         seat.ID,
			FlightId:   seat.FlightID,
			Row:        int32(seat.Row),
			Col:        seat.Col,
			Class:      seatClassToProto(seat.Class),
			PriceAddon: seat.PriceAddon,
			IsTaken:    seat.IsTaken,
		})
	}
	out.Rows = maxRow
	out.Cols = sortedCols(colSet)
	return out, nil
}

func (handler *FlightHandler) InsertAirline(ctx context.Context, req *pb.InsertAirlineRequest) (*pb.Airline, error) {
	role, _ := roleFromCtx(ctx)
	if role != "admin" {
		return nil, status.Error(codes.PermissionDenied, "admin role required")
	}
	if req.GetCode() == "" || req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "code and name are required")
	}
	airline, err := handler.svc.InsertAirline(ctx, service.InsertAirlineInput{
		Code:            req.GetCode(),
		Name:            req.GetName(),
		LogoURL:         req.GetLogoUrl(),
		LogoData:        req.GetLogoData(),
		LogoContentType: req.GetLogoContentType(),
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return airlineToProto(airline), nil
}

func (handler *FlightHandler) ListAirlines(ctx context.Context, _ *commonpb.Empty) (*pb.ListAirlinesResponse, error) {
	airlines, err := handler.svc.ListAirlines(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := &pb.ListAirlinesResponse{}
	for i := range airlines {
		out.Airlines = append(out.Airlines, airlineToProto(&airlines[i]))
	}
	return out, nil
}

func (handler *FlightHandler) ListAirports(ctx context.Context, _ *commonpb.Empty) (*pb.ListAirportsResponse, error) {
	airports, err := handler.svc.ListAirports(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := &pb.ListAirportsResponse{}
	for i := range airports {
		out.Airports = append(out.Airports, airportToProto(&airports[i]))
	}
	return out, nil
}

func (handler *FlightHandler) GetLuggageOptions(ctx context.Context, req *pb.GetLuggageOptionsRequest) (*pb.LuggageOptionsResponse, error) {
	opts, err := handler.svc.GetLuggageOptions(ctx, req.GetFlightId())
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

func (handler *FlightHandler) GetPopularDestinations(ctx context.Context, req *pb.GetPopularDestinationsRequest) (*pb.PopularDestinationsResponse, error) {
	rows, err := handler.svc.GetPopularDestinations(ctx, int(req.GetLimit()))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := &pb.PopularDestinationsResponse{}
	for i := range rows {
		row := &rows[i]
		out.Destinations = append(out.Destinations, &pb.PopularDestination{
			Airport: airportToProto(&row.Airport),
			Rank:    int32(row.Rank),
		})
	}
	return out, nil
}

func flightToProto(flight *domain.Flight, avail int) *pb.Flight {
	return &pb.Flight{
		Id:             flight.ID,
		Airline:        airlineToProto(&flight.Airline),
		FlightNumber:   flight.FlightNumber,
		Origin:         airportToProto(&flight.Origin),
		Destination:    airportToProto(&flight.Dest),
		DepartureAt:    flight.DepartureAt.Unix(),
		ArrivalAt:      flight.ArrivalAt.Unix(),
		TransitCount:   int32(flight.TransitCount),
		BasePrice:      flight.BasePrice,
		Currency:       flight.Currency,
		TotalSeats:     int32(flight.TotalSeats),
		AvailableSeats: int32(avail),
	}
}

func airlineToProto(airline *domain.Airline) *pb.Airline {
	logo := airline.LogoURL
	if len(airline.LogoData) > 0 {
		content := airline.LogoContentType
		if content == "" {
			content = "image/png"
		}
		logo = "data:" + content + ";base64," + base64.StdEncoding.EncodeToString(airline.LogoData)
	}
	return &pb.Airline{Id: airline.ID, Code: airline.Code, Name: airline.Name, LogoUrl: logo}
}

func airportToProto(airport *domain.Airport) *pb.Airport {
	return &pb.Airport{Id: airport.ID, Code: airport.Code, Name: airport.Name, City: airport.City, Country: airport.Country}
}

func seatClassToProto(class string) pb.SeatClass {
	switch class {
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
	for col := range set {
		out = append(out, col)
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j-1] > out[j]; j-- {
			out[j-1], out[j] = out[j], out[j-1]
		}
	}
	return out
}
