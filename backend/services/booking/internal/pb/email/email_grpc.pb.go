

package email

import (
	context "context"
	common "github.com/travelohi/services/booking/internal/pb/common"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)


const _ = grpc.SupportPackageIsVersion9

const (
	EmailService_Ping_FullMethodName                      = "/travelohi.email.EmailService/Ping"
	EmailService_SendRegistrationEmail_FullMethodName     = "/travelohi.email.EmailService/SendRegistrationEmail"
	EmailService_SendPaymentReceipt_FullMethodName        = "/travelohi.email.EmailService/SendPaymentReceipt"
	EmailService_SendNewsletter_FullMethodName            = "/travelohi.email.EmailService/SendNewsletter"
	EmailService_SendPasswordResetEmail_FullMethodName    = "/travelohi.email.EmailService/SendPasswordResetEmail"
	EmailService_SendLoginOtpEmail_FullMethodName         = "/travelohi.email.EmailService/SendLoginOtpEmail"
	EmailService_SendAccountActivatedEmail_FullMethodName = "/travelohi.email.EmailService/SendAccountActivatedEmail"
)


type EmailServiceClient interface {
	Ping(ctx context.Context, in *common.Empty, opts ...grpc.CallOption) (*PingResponse, error)
	SendRegistrationEmail(ctx context.Context, in *SendRegistrationEmailRequest, opts ...grpc.CallOption) (*SendEmailResponse, error)
	SendPaymentReceipt(ctx context.Context, in *SendPaymentReceiptRequest, opts ...grpc.CallOption) (*SendEmailResponse, error)
	SendNewsletter(ctx context.Context, in *SendNewsletterRequest, opts ...grpc.CallOption) (*SendEmailResponse, error)
	SendPasswordResetEmail(ctx context.Context, in *SendPasswordResetEmailRequest, opts ...grpc.CallOption) (*SendEmailResponse, error)
	
	
	SendLoginOtpEmail(ctx context.Context, in *SendLoginOtpEmailRequest, opts ...grpc.CallOption) (*SendEmailResponse, error)
	
	SendAccountActivatedEmail(ctx context.Context, in *SendAccountActivatedEmailRequest, opts ...grpc.CallOption) (*SendEmailResponse, error)
}

type emailServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewEmailServiceClient(cc grpc.ClientConnInterface) EmailServiceClient {
	return &emailServiceClient{cc}
}

func (c *emailServiceClient) Ping(ctx context.Context, in *common.Empty, opts ...grpc.CallOption) (*PingResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(PingResponse)
	err := c.cc.Invoke(ctx, EmailService_Ping_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *emailServiceClient) SendRegistrationEmail(ctx context.Context, in *SendRegistrationEmailRequest, opts ...grpc.CallOption) (*SendEmailResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(SendEmailResponse)
	err := c.cc.Invoke(ctx, EmailService_SendRegistrationEmail_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *emailServiceClient) SendPaymentReceipt(ctx context.Context, in *SendPaymentReceiptRequest, opts ...grpc.CallOption) (*SendEmailResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(SendEmailResponse)
	err := c.cc.Invoke(ctx, EmailService_SendPaymentReceipt_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *emailServiceClient) SendNewsletter(ctx context.Context, in *SendNewsletterRequest, opts ...grpc.CallOption) (*SendEmailResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(SendEmailResponse)
	err := c.cc.Invoke(ctx, EmailService_SendNewsletter_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *emailServiceClient) SendPasswordResetEmail(ctx context.Context, in *SendPasswordResetEmailRequest, opts ...grpc.CallOption) (*SendEmailResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(SendEmailResponse)
	err := c.cc.Invoke(ctx, EmailService_SendPasswordResetEmail_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *emailServiceClient) SendLoginOtpEmail(ctx context.Context, in *SendLoginOtpEmailRequest, opts ...grpc.CallOption) (*SendEmailResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(SendEmailResponse)
	err := c.cc.Invoke(ctx, EmailService_SendLoginOtpEmail_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *emailServiceClient) SendAccountActivatedEmail(ctx context.Context, in *SendAccountActivatedEmailRequest, opts ...grpc.CallOption) (*SendEmailResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(SendEmailResponse)
	err := c.cc.Invoke(ctx, EmailService_SendAccountActivatedEmail_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}


type EmailServiceServer interface {
	Ping(context.Context, *common.Empty) (*PingResponse, error)
	SendRegistrationEmail(context.Context, *SendRegistrationEmailRequest) (*SendEmailResponse, error)
	SendPaymentReceipt(context.Context, *SendPaymentReceiptRequest) (*SendEmailResponse, error)
	SendNewsletter(context.Context, *SendNewsletterRequest) (*SendEmailResponse, error)
	SendPasswordResetEmail(context.Context, *SendPasswordResetEmailRequest) (*SendEmailResponse, error)
	
	
	SendLoginOtpEmail(context.Context, *SendLoginOtpEmailRequest) (*SendEmailResponse, error)
	
	SendAccountActivatedEmail(context.Context, *SendAccountActivatedEmailRequest) (*SendEmailResponse, error)
	mustEmbedUnimplementedEmailServiceServer()
}


type UnimplementedEmailServiceServer struct{}

func (UnimplementedEmailServiceServer) Ping(context.Context, *common.Empty) (*PingResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method Ping not implemented")
}
func (UnimplementedEmailServiceServer) SendRegistrationEmail(context.Context, *SendRegistrationEmailRequest) (*SendEmailResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method SendRegistrationEmail not implemented")
}
func (UnimplementedEmailServiceServer) SendPaymentReceipt(context.Context, *SendPaymentReceiptRequest) (*SendEmailResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method SendPaymentReceipt not implemented")
}
func (UnimplementedEmailServiceServer) SendNewsletter(context.Context, *SendNewsletterRequest) (*SendEmailResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method SendNewsletter not implemented")
}
func (UnimplementedEmailServiceServer) SendPasswordResetEmail(context.Context, *SendPasswordResetEmailRequest) (*SendEmailResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method SendPasswordResetEmail not implemented")
}
func (UnimplementedEmailServiceServer) SendLoginOtpEmail(context.Context, *SendLoginOtpEmailRequest) (*SendEmailResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method SendLoginOtpEmail not implemented")
}
func (UnimplementedEmailServiceServer) SendAccountActivatedEmail(context.Context, *SendAccountActivatedEmailRequest) (*SendEmailResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method SendAccountActivatedEmail not implemented")
}
func (UnimplementedEmailServiceServer) mustEmbedUnimplementedEmailServiceServer() {}
func (UnimplementedEmailServiceServer) testEmbeddedByValue()                      {}


type UnsafeEmailServiceServer interface {
	mustEmbedUnimplementedEmailServiceServer()
}

func RegisterEmailServiceServer(s grpc.ServiceRegistrar, srv EmailServiceServer) {


	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&EmailService_ServiceDesc, srv)
}

func _EmailService_Ping_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(common.Empty)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(EmailServiceServer).Ping(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: EmailService_Ping_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(EmailServiceServer).Ping(ctx, req.(*common.Empty))
	}
	return interceptor(ctx, in, info, handler)
}

func _EmailService_SendRegistrationEmail_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(SendRegistrationEmailRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(EmailServiceServer).SendRegistrationEmail(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: EmailService_SendRegistrationEmail_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(EmailServiceServer).SendRegistrationEmail(ctx, req.(*SendRegistrationEmailRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _EmailService_SendPaymentReceipt_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(SendPaymentReceiptRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(EmailServiceServer).SendPaymentReceipt(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: EmailService_SendPaymentReceipt_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(EmailServiceServer).SendPaymentReceipt(ctx, req.(*SendPaymentReceiptRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _EmailService_SendNewsletter_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(SendNewsletterRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(EmailServiceServer).SendNewsletter(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: EmailService_SendNewsletter_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(EmailServiceServer).SendNewsletter(ctx, req.(*SendNewsletterRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _EmailService_SendPasswordResetEmail_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(SendPasswordResetEmailRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(EmailServiceServer).SendPasswordResetEmail(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: EmailService_SendPasswordResetEmail_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(EmailServiceServer).SendPasswordResetEmail(ctx, req.(*SendPasswordResetEmailRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _EmailService_SendLoginOtpEmail_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(SendLoginOtpEmailRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(EmailServiceServer).SendLoginOtpEmail(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: EmailService_SendLoginOtpEmail_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(EmailServiceServer).SendLoginOtpEmail(ctx, req.(*SendLoginOtpEmailRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _EmailService_SendAccountActivatedEmail_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(SendAccountActivatedEmailRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(EmailServiceServer).SendAccountActivatedEmail(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: EmailService_SendAccountActivatedEmail_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(EmailServiceServer).SendAccountActivatedEmail(ctx, req.(*SendAccountActivatedEmailRequest))
	}
	return interceptor(ctx, in, info, handler)
}


var EmailService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "travelohi.email.EmailService",
	HandlerType: (*EmailServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "Ping",
			Handler:    _EmailService_Ping_Handler,
		},
		{
			MethodName: "SendRegistrationEmail",
			Handler:    _EmailService_SendRegistrationEmail_Handler,
		},
		{
			MethodName: "SendPaymentReceipt",
			Handler:    _EmailService_SendPaymentReceipt_Handler,
		},
		{
			MethodName: "SendNewsletter",
			Handler:    _EmailService_SendNewsletter_Handler,
		},
		{
			MethodName: "SendPasswordResetEmail",
			Handler:    _EmailService_SendPasswordResetEmail_Handler,
		},
		{
			MethodName: "SendLoginOtpEmail",
			Handler:    _EmailService_SendLoginOtpEmail_Handler,
		},
		{
			MethodName: "SendAccountActivatedEmail",
			Handler:    _EmailService_SendAccountActivatedEmail_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "email.proto",
}
