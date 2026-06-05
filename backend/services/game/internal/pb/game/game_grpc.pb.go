

package game

import (
	context "context"
	common "github.com/travelohi/services/game/internal/pb/common"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)


const _ = grpc.SupportPackageIsVersion9

const (
	GameService_Ping_FullMethodName         = "/travelohi.game.GameService/Ping"
	GameService_JoinRoom_FullMethodName     = "/travelohi.game.GameService/JoinRoom"
	GameService_GetRateLimit_FullMethodName = "/travelohi.game.GameService/GetRateLimit"
)


type GameServiceClient interface {
	Ping(ctx context.Context, in *common.Empty, opts ...grpc.CallOption) (*PingResponse, error)
	JoinRoom(ctx context.Context, opts ...grpc.CallOption) (grpc.BidiStreamingClient[ClientFrame, ServerFrame], error)
	GetRateLimit(ctx context.Context, in *common.Empty, opts ...grpc.CallOption) (*RateLimitInfo, error)
}

type gameServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewGameServiceClient(cc grpc.ClientConnInterface) GameServiceClient {
	return &gameServiceClient{cc}
}

func (c *gameServiceClient) Ping(ctx context.Context, in *common.Empty, opts ...grpc.CallOption) (*PingResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(PingResponse)
	err := c.cc.Invoke(ctx, GameService_Ping_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *gameServiceClient) JoinRoom(ctx context.Context, opts ...grpc.CallOption) (grpc.BidiStreamingClient[ClientFrame, ServerFrame], error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	stream, err := c.cc.NewStream(ctx, &GameService_ServiceDesc.Streams[0], GameService_JoinRoom_FullMethodName, cOpts...)
	if err != nil {
		return nil, err
	}
	x := &grpc.GenericClientStream[ClientFrame, ServerFrame]{ClientStream: stream}
	return x, nil
}


type GameService_JoinRoomClient = grpc.BidiStreamingClient[ClientFrame, ServerFrame]

func (c *gameServiceClient) GetRateLimit(ctx context.Context, in *common.Empty, opts ...grpc.CallOption) (*RateLimitInfo, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(RateLimitInfo)
	err := c.cc.Invoke(ctx, GameService_GetRateLimit_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}


type GameServiceServer interface {
	Ping(context.Context, *common.Empty) (*PingResponse, error)
	JoinRoom(grpc.BidiStreamingServer[ClientFrame, ServerFrame]) error
	GetRateLimit(context.Context, *common.Empty) (*RateLimitInfo, error)
	mustEmbedUnimplementedGameServiceServer()
}


type UnimplementedGameServiceServer struct{}

func (UnimplementedGameServiceServer) Ping(context.Context, *common.Empty) (*PingResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method Ping not implemented")
}
func (UnimplementedGameServiceServer) JoinRoom(grpc.BidiStreamingServer[ClientFrame, ServerFrame]) error {
	return status.Error(codes.Unimplemented, "method JoinRoom not implemented")
}
func (UnimplementedGameServiceServer) GetRateLimit(context.Context, *common.Empty) (*RateLimitInfo, error) {
	return nil, status.Error(codes.Unimplemented, "method GetRateLimit not implemented")
}
func (UnimplementedGameServiceServer) mustEmbedUnimplementedGameServiceServer() {}
func (UnimplementedGameServiceServer) testEmbeddedByValue()                     {}


type UnsafeGameServiceServer interface {
	mustEmbedUnimplementedGameServiceServer()
}

func RegisterGameServiceServer(s grpc.ServiceRegistrar, srv GameServiceServer) {


	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&GameService_ServiceDesc, srv)
}

func _GameService_Ping_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(common.Empty)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(GameServiceServer).Ping(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: GameService_Ping_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(GameServiceServer).Ping(ctx, req.(*common.Empty))
	}
	return interceptor(ctx, in, info, handler)
}

func _GameService_JoinRoom_Handler(srv interface{}, stream grpc.ServerStream) error {
	return srv.(GameServiceServer).JoinRoom(&grpc.GenericServerStream[ClientFrame, ServerFrame]{ServerStream: stream})
}


type GameService_JoinRoomServer = grpc.BidiStreamingServer[ClientFrame, ServerFrame]

func _GameService_GetRateLimit_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(common.Empty)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(GameServiceServer).GetRateLimit(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: GameService_GetRateLimit_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(GameServiceServer).GetRateLimit(ctx, req.(*common.Empty))
	}
	return interceptor(ctx, in, info, handler)
}


var GameService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "travelohi.game.GameService",
	HandlerType: (*GameServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "Ping",
			Handler:    _GameService_Ping_Handler,
		},
		{
			MethodName: "GetRateLimit",
			Handler:    _GameService_GetRateLimit_Handler,
		},
	},
	Streams: []grpc.StreamDesc{
		{
			StreamName:    "JoinRoom",
			Handler:       _GameService_JoinRoom_Handler,
			ServerStreams: true,
			ClientStreams: true,
		},
	},
	Metadata: "game.proto",
}
