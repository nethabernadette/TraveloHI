package handler

import (
	"context"

	"github.com/travelohi/services/user/internal/interceptor"
	commonpb "github.com/travelohi/services/user/internal/pb/common"
	pb "github.com/travelohi/services/user/internal/pb/user"
	"github.com/travelohi/services/user/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UserHandler struct {
	pb.UnimplementedUserServiceServer
	svc service.UserService
}

func NewUserHandler(svc service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

func (h *UserHandler) Ping(ctx context.Context, _ *commonpb.Empty) (*pb.PingResponse, error) {
	return &pb.PingResponse{Message: "pong from user-service"}, nil
}


func (h *UserHandler) CreateProfile(ctx context.Context, req *pb.CreateProfileRequest) (*pb.Profile, error) {
	p, err := h.svc.CreateProfile(ctx, req)
	if err != nil {
		return nil, err
	}
	return service.ToProto(p), nil
}

func (h *UserHandler) GetProfile(ctx context.Context, _ *pb.GetProfileRequest) (*pb.Profile, error) {
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	p, err := h.svc.GetProfile(ctx, uid)
	if err != nil {
		return nil, err
	}
	return service.ToProto(p), nil
}

func (h *UserHandler) UpdateProfile(ctx context.Context, req *pb.UpdateProfileRequest) (*pb.Profile, error) {
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	p, err := h.svc.UpdateProfile(ctx, uid, req)
	if err != nil {
		return nil, err
	}
	return service.ToProto(p), nil
}

func (h *UserHandler) SetNewsletterSubscription(ctx context.Context, req *pb.SetNewsletterRequest) (*pb.Profile, error) {
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	p, err := h.svc.SetNewsletterSubscription(ctx, uid, req.GetSubscribed())
	if err != nil {
		return nil, err
	}
	return service.ToProto(p), nil
}

func (h *UserHandler) ListPaymentMethods(ctx context.Context, _ *pb.ListPaymentMethodsRequest) (*pb.ListPaymentMethodsResponse, error) {
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	methods, err := h.svc.ListPaymentMethods(ctx, uid)
	if err != nil {
		return nil, err
	}
	out := &pb.ListPaymentMethodsResponse{}
	for i := range methods {
		out.Methods = append(out.Methods, service.PaymentMethodToProto(&methods[i]))
	}
	return out, nil
}

func (h *UserHandler) AddPaymentMethod(ctx context.Context, req *pb.AddPaymentMethodRequest) (*pb.PaymentMethod, error) {
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	m, err := h.svc.AddPaymentMethod(ctx, uid, req)
	if err != nil {
		return nil, err
	}
	return service.PaymentMethodToProto(m), nil
}

func (h *UserHandler) RemovePaymentMethod(ctx context.Context, req *pb.RemovePaymentMethodRequest) (*commonpb.Empty, error) {
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	if err := h.svc.RemovePaymentMethod(ctx, uid, req.GetId()); err != nil {
		return nil, err
	}
	return &commonpb.Empty{}, nil
}

func (h *UserHandler) ListBankAccounts(ctx context.Context, _ *pb.ListBankAccountsRequest) (*pb.ListBankAccountsResponse, error) {
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	accts, err := h.svc.ListBankAccounts(ctx, uid)
	if err != nil {
		return nil, err
	}
	out := &pb.ListBankAccountsResponse{}
	for i := range accts {
		out.Accounts = append(out.Accounts, service.BankAccountToProto(&accts[i]))
	}
	return out, nil
}

func (h *UserHandler) AddBankAccount(ctx context.Context, req *pb.AddBankAccountRequest) (*pb.BankAccount, error) {
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	b, err := h.svc.AddBankAccount(ctx, uid, req)
	if err != nil {
		return nil, err
	}
	return service.BankAccountToProto(b), nil
}

func (h *UserHandler) RemoveBankAccount(ctx context.Context, req *pb.RemoveBankAccountRequest) (*commonpb.Empty, error) {
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	if err := h.svc.RemoveBankAccount(ctx, uid, req.GetId()); err != nil {
		return nil, err
	}
	return &commonpb.Empty{}, nil
}


func (h *UserHandler) LookupUsers(ctx context.Context, req *pb.LookupUsersRequest) (*pb.LookupUsersResponse, error) {
	role, _ := interceptor.RoleFrom(ctx)
	if role != "admin" {
		return nil, status.Error(codes.PermissionDenied, "admin role required")
	}
	profiles, err := h.svc.LookupUsers(ctx, req.GetUserIds())
	if err != nil {
		return nil, err
	}
	out := &pb.LookupUsersResponse{}
	for i := range profiles {
		p := &profiles[i]
		out.Users = append(out.Users, &pb.UserInfo{
			UserId:             p.UserID,
			Email:              p.Email,
			FirstName:          p.FirstName,
			LastName:           p.LastName,
			AvatarData:         p.AvatarData,
			AvatarContentType:  p.AvatarContentType,
		})
	}
	return out, nil
}


func (h *UserHandler) GetPublicProfiles(ctx context.Context, req *pb.LookupUsersRequest) (*pb.LookupUsersResponse, error) {
	profiles, err := h.svc.LookupUsers(ctx, req.GetUserIds())
	if err != nil {
		return nil, err
	}
	out := &pb.LookupUsersResponse{}
	for i := range profiles {
		p := &profiles[i]
		out.Users = append(out.Users, &pb.UserInfo{
			UserId:            p.UserID,
			Email:             p.Email,
			FirstName:         p.FirstName,
			LastName:          p.LastName,
			AvatarData:        p.AvatarData,
			AvatarContentType: p.AvatarContentType,
		})
	}
	return out, nil
}
