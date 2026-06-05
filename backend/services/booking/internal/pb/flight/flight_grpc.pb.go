

package flight

import (
	context "context"
	common "github.com/travelohi/services/booking/internal/pb/common"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)


const _ = grpc.SupportPackageIsVersion9

const (
	FlightService_Ping_FullMethodName                   = "/travelohi.flight.FlightService/Ping"
	FlightService_Search_FullMethodName                 = "/travelohi.flight.FlightService/Search"
	FlightService_GetFlight_FullMethodName              = "/travelohi.flight.FlightService/GetFlight"
	FlightService_GetSeatMap_FullMethodName             = "/travelohi.flight.FlightService/GetSeatMap"
	FlightService_ListAirlines_FullMethodName           = "/travelohi.flight.FlightService/ListAirlines"
	FlightService_ListAirports_FullMethodName           = "/travelohi.flight.FlightService/ListAirports"
	FlightService_GetLuggageOptions_FullMethodName      = "/travelohi.flight.FlightService/GetLuggageOptions"
	FlightService_GetPopularDestinations_FullMethodName = "/travelohi.flight.FlightService/GetPopularDestinations"
	FlightService_InsertAirline_FullMethodName          = "/travelohi.flight.FlightService/InsertAirline"
)


type FlightServiceClient interface {
	Ping(ctx context.Context, in *common.Empty, opts ...grpc.CallOption) (*PingResponse, error)
	Search(ctx context.Context, in *SearchRequest, opts ...grpc.CallOption) (*SearchResponse, error)
	GetFlight(ctx context.Context, in *GetFlightRequest, opts ...grpc.CallOption) (*Flight, error)
	GetSeatMap(ctx context.Context, in *GetSeatMapRequest, opts ...grpc.CallOption) (*SeatMap, error)
	ListAirlines(ctx context.Context, in *common.Empty, opts ...grpc.CallOption) (*ListAirlinesResponse, error)
	ListAirports(ctx context.Context, in *common.Empty, opts ...grpc.CallOption) (*ListAirportsResponse, error)
	GetLuggageOptions(ctx context.Context, in *GetLuggageOptionsRequest, opts ...grpc.CallOption) (*LuggageOptionsResponse, error)
	GetPopularDestinations(ctx context.Context, in *GetPopularDestinationsRequest, opts ...grpc.CallOption) (*PopularDestinationsResponse, error)
	
	InsertAirline(ctx context.Context, in *InsertAirlineRequest, opts ...grpc.CallOption) (*Airline, error)
}

type flightServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewFlightServiceClient(cc grpc.ClientConnInterface) FlightServiceClient {
	return &flightServiceClient{cc}
}

func (c *flightServiceClient) Ping(ctx context.Context, in *common.Empty, opts ...grpc.CallOption) (*PingResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(PingResponse)
	err := c.cc.Invoke(ctx, FlightService_Ping_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *flightServiceClient) Search(ctx context.Context, in *SearchRequest, opts ...grpc.CallOption) (*SearchResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(SearchResponse)
	err := c.cc.Invoke(ctx, FlightService_Search_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *flightServiceClient) GetFlight(ctx context.Context, in *GetFlightRequest, opts ...grpc.CallOption) (*Flight, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(Flight)
	err := c.cc.Invoke(ctx, FlightService_GetFlight_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *flightServiceClient) GetSeatMap(ctx context.Context, in *GetSeatMapRequest, opts ...grpc.CallOption) (*SeatMap, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(SeatMap)
	err := c.cc.Invoke(ctx, FlightService_GetSeatMap_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *flightServiceClient) ListAirlines(ctx context.Context, in *common.Empty, opts ...grpc.CallOption) (*ListAirlinesResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(ListAirlinesResponse)
	err := c.cc.Invoke(ctx, FlightService_ListAirlines_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *flightServiceClient) ListAirports(ctx context.Context, in *common.Empty, opts ...grpc.CallOption) (*ListAirportsResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(ListAirportsResponse)
	err := c.cc.Invoke(ctx, FlightService_ListAirports_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *flightServiceClient) GetLuggageOptions(ctx context.Context, in *GetLuggageOptionsRequest, opts ...grpc.CallOption) (*LuggageOptionsResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(LuggageOptionsResponse)
	err := c.cc.Invoke(ctx, FlightService_GetLuggageOptions_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *flightServiceClient) GetPopularDestinations(ctx context.Context, in *GetPopularDestinationsRequest, opts ...grpc.CallOption) (*PopularDestinationsResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(PopularDestinationsResponse)
	err := c.cc.Invoke(ctx, FlightService_GetPopularDestinations_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *flightServiceClient) InsertAirline(ctx context.Context, in *InsertAirlineRequest, opts ...grpc.CallOption) (*Airline, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(Airline)
	err := c.cc.Invoke(ctx, FlightService_InsertAirline_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}


type FlightServiceServer interface {
	Ping(context.Context, *common.Empty) (*PingResponse, error)
	Search(context.Context, *SearchRequest) (*SearchResponse, error)
	GetFlight(context.Context, *GetFlightRequest) (*Flight, error)
	GetSeatMap(context.Context, *GetSeatMapRequest) (*SeatMap, error)
	ListAirlines(context.Context, *common.Empty) (*ListAirlinesResponse, error)
	ListAirports(context.Context, *common.Empty) (*ListAirportsResponse, error)
	GetLuggageOptions(context.Context, *GetLuggageOptionsRequest) (*LuggageOptionsResponse, error)
	GetPopularDestinations(context.Context, *GetPopularDestinationsRequest) (*PopularDestinationsResponse, error)
	
	InsertAirline(context.Context, *InsertAirlineRequest) (*Airline, error)
	mustEmbedUnimplementedFlightServiceServer()
}


type UnimplementedFlightServiceServer struct{}

func (UnimplementedFlightServiceServer) Ping(context.Context, *common.Empty) (*PingResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method Ping not implemented")
}
func (UnimplementedFlightServiceServer) Search(context.Context, *SearchRequest) (*SearchResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method Search not implemented")
}
func (UnimplementedFlightServiceServer) GetFlight(context.Context, *GetFlightRequest) (*Flight, error) {
	return nil, status.Error(codes.Unimplemented, "method GetFlight not implemented")
}
func (UnimplementedFlightServiceServer) GetSeatMap(context.Context, *GetSeatMapRequest) (*SeatMap, error) {
	return nil, status.Error(codes.Unimplemented, "method GetSeatMap not implemented")
}
func (UnimplementedFlightServiceServer) ListAirlines(context.Context, *common.Empty) (*ListAirlinesResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method ListAirlines not implemented")
}
func (UnimplementedFlightServiceServer) ListAirports(context.Context, *common.Empty) (*ListAirportsResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method ListAirports not implemented")
}
func (UnimplementedFlightServiceServer) GetLuggageOptions(context.Context, *GetLuggageOptionsRequest) (*LuggageOptionsResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method GetLuggageOptions not implemented")
}
func (UnimplementedFlightServiceServer) GetPopularDestinations(context.Context, *GetPopularDestinationsRequest) (*PopularDestinationsResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method GetPopularDestinations not implemented")
}
func (UnimplementedFlightServiceServer) InsertAirline(context.Context, *InsertAirlineRequest) (*Airline, error) {
	return nil, status.Error(codes.Unimplemented, "method InsertAirline not implemented")
}
func (UnimplementedFlightServiceServer) mustEmbedUnimplementedFlightServiceServer() {}
func (UnimplementedFlightServiceServer) testEmbeddedByValue()                       {}


type UnsafeFlightServiceServer interface {
	mustEmbedUnimplementedFlightServiceServer()
}

func RegisterFlightServiceServer(s grpc.ServiceRegistrar, srv FlightServiceServer) {


	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&FlightService_ServiceDesc, srv)
}

func _FlightService_Ping_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(common.Empty)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(FlightServiceServer).Ping(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: FlightService_Ping_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(FlightServiceServer).Ping(ctx, req.(*common.Empty))
	}
	return interceptor(ctx, in, info, handler)
}

func _FlightService_Search_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(SearchRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(FlightServiceServer).Search(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: FlightService_Search_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(FlightServiceServer).Search(ctx, req.(*SearchRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _FlightService_GetFlight_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetFlightRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(FlightServiceServer).GetFlight(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: FlightService_GetFlight_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(FlightServiceServer).GetFlight(ctx, req.(*GetFlightRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _FlightService_GetSeatMap_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetSeatMapRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(FlightServiceServer).GetSeatMap(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: FlightService_GetSeatMap_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(FlightServiceServer).GetSeatMap(ctx, req.(*GetSeatMapRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _FlightService_ListAirlines_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(common.Empty)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(FlightServiceServer).ListAirlines(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: FlightService_ListAirlines_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(FlightServiceServer).ListAirlines(ctx, req.(*common.Empty))
	}
	return interceptor(ctx, in, info, handler)
}

func _FlightService_ListAirports_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(common.Empty)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(FlightServiceServer).ListAirports(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: FlightService_ListAirports_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(FlightServiceServer).ListAirports(ctx, req.(*common.Empty))
	}
	return interceptor(ctx, in, info, handler)
}

func _FlightService_GetLuggageOptions_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetLuggageOptionsRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(FlightServiceServer).GetLuggageOptions(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: FlightService_GetLuggageOptions_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(FlightServiceServer).GetLuggageOptions(ctx, req.(*GetLuggageOptionsRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _FlightService_GetPopularDestinations_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetPopularDestinationsRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(FlightServiceServer).GetPopularDestinations(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: FlightService_GetPopularDestinations_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(FlightServiceServer).GetPopularDestinations(ctx, req.(*GetPopularDestinationsRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _FlightService_InsertAirline_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(InsertAirlineRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(FlightServiceServer).InsertAirline(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: FlightService_InsertAirline_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(FlightServiceServer).InsertAirline(ctx, req.(*InsertAirlineRequest))
	}
	return interceptor(ctx, in, info, handler)
}


var FlightService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "travelohi.flight.FlightService",
	HandlerType: (*FlightServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "Ping",
			Handler:    _FlightService_Ping_Handler,
		},
		{
			MethodName: "Search",
			Handler:    _FlightService_Search_Handler,
		},
		{
			MethodName: "GetFlight",
			Handler:    _FlightService_GetFlight_Handler,
		},
		{
			MethodName: "GetSeatMap",
			Handler:    _FlightService_GetSeatMap_Handler,
		},
		{
			MethodName: "ListAirlines",
			Handler:    _FlightService_ListAirlines_Handler,
		},
		{
			MethodName: "ListAirports",
			Handler:    _FlightService_ListAirports_Handler,
		},
		{
			MethodName: "GetLuggageOptions",
			Handler:    _FlightService_GetLuggageOptions_Handler,
		},
		{
			MethodName: "GetPopularDestinations",
			Handler:    _FlightService_GetPopularDestinations_Handler,
		},
		{
			MethodName: "InsertAirline",
			Handler:    _FlightService_InsertAirline_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "flight.proto",
}
