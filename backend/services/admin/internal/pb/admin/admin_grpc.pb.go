

package admin

import (
	context "context"
	common "github.com/travelohi/services/admin/internal/pb/common"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)


const _ = grpc.SupportPackageIsVersion9

const (
	AdminService_Ping_FullMethodName            = "/travelohi.admin.AdminService/Ping"
	AdminService_ListUsers_FullMethodName       = "/travelohi.admin.AdminService/ListUsers"
	AdminService_BanUser_FullMethodName         = "/travelohi.admin.AdminService/BanUser"
	AdminService_UnbanUser_FullMethodName       = "/travelohi.admin.AdminService/UnbanUser"
	AdminService_ListPromoCodes_FullMethodName  = "/travelohi.admin.AdminService/ListPromoCodes"
	AdminService_InsertPromoCode_FullMethodName = "/travelohi.admin.AdminService/InsertPromoCode"
	AdminService_UpdatePromoCode_FullMethodName = "/travelohi.admin.AdminService/UpdatePromoCode"
	AdminService_InsertHotel_FullMethodName     = "/travelohi.admin.AdminService/InsertHotel"
	AdminService_InsertAirline_FullMethodName   = "/travelohi.admin.AdminService/InsertAirline"
	AdminService_SendNewsletter_FullMethodName  = "/travelohi.admin.AdminService/SendNewsletter"
	AdminService_GetAuditLog_FullMethodName     = "/travelohi.admin.AdminService/GetAuditLog"
)


type AdminServiceClient interface {
	Ping(ctx context.Context, in *common.Empty, opts ...grpc.CallOption) (*PingResponse, error)
	
	ListUsers(ctx context.Context, in *ListUsersRequest, opts ...grpc.CallOption) (*ListUsersResponse, error)
	BanUser(ctx context.Context, in *BanUserRequest, opts ...grpc.CallOption) (*common.Empty, error)
	UnbanUser(ctx context.Context, in *UnbanUserRequest, opts ...grpc.CallOption) (*common.Empty, error)
	
	ListPromoCodes(ctx context.Context, in *common.Empty, opts ...grpc.CallOption) (*ListPromoCodesResponse, error)
	InsertPromoCode(ctx context.Context, in *InsertPromoCodeRequest, opts ...grpc.CallOption) (*PromoCode, error)
	UpdatePromoCode(ctx context.Context, in *UpdatePromoCodeRequest, opts ...grpc.CallOption) (*PromoCode, error)
	
	InsertHotel(ctx context.Context, in *InsertHotelRequest, opts ...grpc.CallOption) (*InsertHotelResponse, error)
	InsertAirline(ctx context.Context, in *InsertAirlineRequest, opts ...grpc.CallOption) (*InsertAirlineResponse, error)
	
	SendNewsletter(ctx context.Context, in *SendNewsletterRequest, opts ...grpc.CallOption) (*SendNewsletterResponse, error)
	
	GetAuditLog(ctx context.Context, in *GetAuditLogRequest, opts ...grpc.CallOption) (*AuditLogPage, error)
}

type adminServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewAdminServiceClient(cc grpc.ClientConnInterface) AdminServiceClient {
	return &adminServiceClient{cc}
}

func (c *adminServiceClient) Ping(ctx context.Context, in *common.Empty, opts ...grpc.CallOption) (*PingResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(PingResponse)
	err := c.cc.Invoke(ctx, AdminService_Ping_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *adminServiceClient) ListUsers(ctx context.Context, in *ListUsersRequest, opts ...grpc.CallOption) (*ListUsersResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(ListUsersResponse)
	err := c.cc.Invoke(ctx, AdminService_ListUsers_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *adminServiceClient) BanUser(ctx context.Context, in *BanUserRequest, opts ...grpc.CallOption) (*common.Empty, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(common.Empty)
	err := c.cc.Invoke(ctx, AdminService_BanUser_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *adminServiceClient) UnbanUser(ctx context.Context, in *UnbanUserRequest, opts ...grpc.CallOption) (*common.Empty, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(common.Empty)
	err := c.cc.Invoke(ctx, AdminService_UnbanUser_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *adminServiceClient) ListPromoCodes(ctx context.Context, in *common.Empty, opts ...grpc.CallOption) (*ListPromoCodesResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(ListPromoCodesResponse)
	err := c.cc.Invoke(ctx, AdminService_ListPromoCodes_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *adminServiceClient) InsertPromoCode(ctx context.Context, in *InsertPromoCodeRequest, opts ...grpc.CallOption) (*PromoCode, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(PromoCode)
	err := c.cc.Invoke(ctx, AdminService_InsertPromoCode_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *adminServiceClient) UpdatePromoCode(ctx context.Context, in *UpdatePromoCodeRequest, opts ...grpc.CallOption) (*PromoCode, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(PromoCode)
	err := c.cc.Invoke(ctx, AdminService_UpdatePromoCode_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *adminServiceClient) InsertHotel(ctx context.Context, in *InsertHotelRequest, opts ...grpc.CallOption) (*InsertHotelResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(InsertHotelResponse)
	err := c.cc.Invoke(ctx, AdminService_InsertHotel_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *adminServiceClient) InsertAirline(ctx context.Context, in *InsertAirlineRequest, opts ...grpc.CallOption) (*InsertAirlineResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(InsertAirlineResponse)
	err := c.cc.Invoke(ctx, AdminService_InsertAirline_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *adminServiceClient) SendNewsletter(ctx context.Context, in *SendNewsletterRequest, opts ...grpc.CallOption) (*SendNewsletterResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(SendNewsletterResponse)
	err := c.cc.Invoke(ctx, AdminService_SendNewsletter_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *adminServiceClient) GetAuditLog(ctx context.Context, in *GetAuditLogRequest, opts ...grpc.CallOption) (*AuditLogPage, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(AuditLogPage)
	err := c.cc.Invoke(ctx, AdminService_GetAuditLog_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}


type AdminServiceServer interface {
	Ping(context.Context, *common.Empty) (*PingResponse, error)
	
	ListUsers(context.Context, *ListUsersRequest) (*ListUsersResponse, error)
	BanUser(context.Context, *BanUserRequest) (*common.Empty, error)
	UnbanUser(context.Context, *UnbanUserRequest) (*common.Empty, error)
	
	ListPromoCodes(context.Context, *common.Empty) (*ListPromoCodesResponse, error)
	InsertPromoCode(context.Context, *InsertPromoCodeRequest) (*PromoCode, error)
	UpdatePromoCode(context.Context, *UpdatePromoCodeRequest) (*PromoCode, error)
	
	InsertHotel(context.Context, *InsertHotelRequest) (*InsertHotelResponse, error)
	InsertAirline(context.Context, *InsertAirlineRequest) (*InsertAirlineResponse, error)
	
	SendNewsletter(context.Context, *SendNewsletterRequest) (*SendNewsletterResponse, error)
	
	GetAuditLog(context.Context, *GetAuditLogRequest) (*AuditLogPage, error)
	mustEmbedUnimplementedAdminServiceServer()
}


type UnimplementedAdminServiceServer struct{}

func (UnimplementedAdminServiceServer) Ping(context.Context, *common.Empty) (*PingResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method Ping not implemented")
}
func (UnimplementedAdminServiceServer) ListUsers(context.Context, *ListUsersRequest) (*ListUsersResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method ListUsers not implemented")
}
func (UnimplementedAdminServiceServer) BanUser(context.Context, *BanUserRequest) (*common.Empty, error) {
	return nil, status.Error(codes.Unimplemented, "method BanUser not implemented")
}
func (UnimplementedAdminServiceServer) UnbanUser(context.Context, *UnbanUserRequest) (*common.Empty, error) {
	return nil, status.Error(codes.Unimplemented, "method UnbanUser not implemented")
}
func (UnimplementedAdminServiceServer) ListPromoCodes(context.Context, *common.Empty) (*ListPromoCodesResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method ListPromoCodes not implemented")
}
func (UnimplementedAdminServiceServer) InsertPromoCode(context.Context, *InsertPromoCodeRequest) (*PromoCode, error) {
	return nil, status.Error(codes.Unimplemented, "method InsertPromoCode not implemented")
}
func (UnimplementedAdminServiceServer) UpdatePromoCode(context.Context, *UpdatePromoCodeRequest) (*PromoCode, error) {
	return nil, status.Error(codes.Unimplemented, "method UpdatePromoCode not implemented")
}
func (UnimplementedAdminServiceServer) InsertHotel(context.Context, *InsertHotelRequest) (*InsertHotelResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method InsertHotel not implemented")
}
func (UnimplementedAdminServiceServer) InsertAirline(context.Context, *InsertAirlineRequest) (*InsertAirlineResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method InsertAirline not implemented")
}
func (UnimplementedAdminServiceServer) SendNewsletter(context.Context, *SendNewsletterRequest) (*SendNewsletterResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method SendNewsletter not implemented")
}
func (UnimplementedAdminServiceServer) GetAuditLog(context.Context, *GetAuditLogRequest) (*AuditLogPage, error) {
	return nil, status.Error(codes.Unimplemented, "method GetAuditLog not implemented")
}
func (UnimplementedAdminServiceServer) mustEmbedUnimplementedAdminServiceServer() {}
func (UnimplementedAdminServiceServer) testEmbeddedByValue()                      {}


type UnsafeAdminServiceServer interface {
	mustEmbedUnimplementedAdminServiceServer()
}

func RegisterAdminServiceServer(s grpc.ServiceRegistrar, srv AdminServiceServer) {


	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&AdminService_ServiceDesc, srv)
}

func _AdminService_Ping_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(common.Empty)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AdminServiceServer).Ping(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: AdminService_Ping_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AdminServiceServer).Ping(ctx, req.(*common.Empty))
	}
	return interceptor(ctx, in, info, handler)
}

func _AdminService_ListUsers_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ListUsersRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AdminServiceServer).ListUsers(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: AdminService_ListUsers_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AdminServiceServer).ListUsers(ctx, req.(*ListUsersRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _AdminService_BanUser_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(BanUserRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AdminServiceServer).BanUser(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: AdminService_BanUser_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AdminServiceServer).BanUser(ctx, req.(*BanUserRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _AdminService_UnbanUser_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(UnbanUserRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AdminServiceServer).UnbanUser(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: AdminService_UnbanUser_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AdminServiceServer).UnbanUser(ctx, req.(*UnbanUserRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _AdminService_ListPromoCodes_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(common.Empty)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AdminServiceServer).ListPromoCodes(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: AdminService_ListPromoCodes_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AdminServiceServer).ListPromoCodes(ctx, req.(*common.Empty))
	}
	return interceptor(ctx, in, info, handler)
}

func _AdminService_InsertPromoCode_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(InsertPromoCodeRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AdminServiceServer).InsertPromoCode(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: AdminService_InsertPromoCode_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AdminServiceServer).InsertPromoCode(ctx, req.(*InsertPromoCodeRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _AdminService_UpdatePromoCode_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(UpdatePromoCodeRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AdminServiceServer).UpdatePromoCode(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: AdminService_UpdatePromoCode_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AdminServiceServer).UpdatePromoCode(ctx, req.(*UpdatePromoCodeRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _AdminService_InsertHotel_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(InsertHotelRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AdminServiceServer).InsertHotel(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: AdminService_InsertHotel_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AdminServiceServer).InsertHotel(ctx, req.(*InsertHotelRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _AdminService_InsertAirline_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(InsertAirlineRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AdminServiceServer).InsertAirline(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: AdminService_InsertAirline_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AdminServiceServer).InsertAirline(ctx, req.(*InsertAirlineRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _AdminService_SendNewsletter_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(SendNewsletterRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AdminServiceServer).SendNewsletter(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: AdminService_SendNewsletter_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AdminServiceServer).SendNewsletter(ctx, req.(*SendNewsletterRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _AdminService_GetAuditLog_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetAuditLogRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AdminServiceServer).GetAuditLog(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: AdminService_GetAuditLog_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AdminServiceServer).GetAuditLog(ctx, req.(*GetAuditLogRequest))
	}
	return interceptor(ctx, in, info, handler)
}


var AdminService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "travelohi.admin.AdminService",
	HandlerType: (*AdminServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "Ping",
			Handler:    _AdminService_Ping_Handler,
		},
		{
			MethodName: "ListUsers",
			Handler:    _AdminService_ListUsers_Handler,
		},
		{
			MethodName: "BanUser",
			Handler:    _AdminService_BanUser_Handler,
		},
		{
			MethodName: "UnbanUser",
			Handler:    _AdminService_UnbanUser_Handler,
		},
		{
			MethodName: "ListPromoCodes",
			Handler:    _AdminService_ListPromoCodes_Handler,
		},
		{
			MethodName: "InsertPromoCode",
			Handler:    _AdminService_InsertPromoCode_Handler,
		},
		{
			MethodName: "UpdatePromoCode",
			Handler:    _AdminService_UpdatePromoCode_Handler,
		},
		{
			MethodName: "InsertHotel",
			Handler:    _AdminService_InsertHotel_Handler,
		},
		{
			MethodName: "InsertAirline",
			Handler:    _AdminService_InsertAirline_Handler,
		},
		{
			MethodName: "SendNewsletter",
			Handler:    _AdminService_SendNewsletter_Handler,
		},
		{
			MethodName: "GetAuditLog",
			Handler:    _AdminService_GetAuditLog_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "admin.proto",
}
