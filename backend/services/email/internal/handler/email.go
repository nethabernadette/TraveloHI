package handler

import (
	"context"
	"time"

	"github.com/travelohi/backend/services/email/internal/pb/common"
	pb "github.com/travelohi/backend/services/email/internal/pb/email"
	"github.com/travelohi/backend/services/email/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type EmailHandler struct {
	pb.UnimplementedEmailServiceServer
	svc service.EmailService
}

func NewEmailHandler(svc service.EmailService) *EmailHandler {
	return &EmailHandler{svc: svc}
}

func (handler *EmailHandler) Ping(ctx context.Context, _ *common.Empty) (*pb.PingResponse, error) {
	return &pb.PingResponse{Message: "pong from email-service"}, nil
}

func (handler *EmailHandler) SendRegistrationEmail(ctx context.Context, req *pb.SendRegistrationEmailRequest) (*pb.SendEmailResponse, error) {
	if req.GetToEmail() == "" {
		return nil, status.Error(codes.InvalidArgument, "to_email is required")
	}

	expFormatted := ""
	if ts := req.GetExpiresAt(); ts > 0 {
		expFormatted = time.Unix(ts, 0).UTC().Format("15.04 UTC on Jan 2, 2006")
	}

	vars := struct {
		FirstName string
		OTPCode string
		ExpiresAtFormatted string
	}{
		FirstName: req.GetFirstName(),
		OTPCode: req.GetOtpCode(),
		ExpiresAtFormatted: expFormatted,
	}
	id, err := handler.svc.Send(ctx, "registration", req.GetToEmail(), "Welcome to TraveloHI - verify your email", vars)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "send registration email: %v", err)
	}
	return &pb.SendEmailResponse{Sent: true, MessageId: id}, nil
}

func (handler *EmailHandler) SendAccountActivatedEmail(ctx context.Context, req *pb.SendAccountActivatedEmailRequest) (*pb.SendEmailResponse, error) {
	if req.GetToEmail() == "" {
		return nil, status.Error(codes.InvalidArgument, "to_email is required")
	}
	vars := struct {
		FirstName string
	}{
		FirstName: req.GetFirstName(),
	}
	id, err := handler.svc.Send(ctx, "account-activated", req.GetToEmail(), "Your TraveloHI account is now active", vars)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "send account activated email: %v", err)
	}
	return &pb.SendEmailResponse{Sent: true, MessageId: id}, nil
}

func (h *EmailHandler) SendPaymentReceipt(ctx context.Context, req *pb.SendPaymentReceiptRequest) (*pb.SendEmailResponse, error) {
	if req.GetToEmail() == "" {
		return nil, status.Error(codes.InvalidArgument, "to_email is required")
	}
	if req.GetOrderId() == "" {
		return nil, status.Error(codes.InvalidArgument, "order_id is required")
	}
	vars := struct {
		FirstName     string
		OrderID       string
		TotalAmount   string
		Currency      string
		PaymentMethod string
	}{
		FirstName:     req.GetFirstName(),
		OrderID:       req.GetOrderId(),
		TotalAmount:   req.GetTotalAmount(),
		Currency:      req.GetCurrency(),
		PaymentMethod: req.GetPaymentMethod(),
	}
	subject := "Your TraveloHI receipt — order " + req.GetOrderId()
	id, err := h.svc.Send(ctx, "payment-receipt", req.GetToEmail(), subject, vars)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "send payment receipt: %v", err)
	}
	return &pb.SendEmailResponse{Sent: true, MessageId: id}, nil
}

func (handler *EmailHandler) SendPasswordResetEmail(ctx context.Context, req *pb.SendPasswordResetEmailRequest) (*pb.SendEmailResponse, error) {
	if req.GetToEmail() == "" {
		return nil, status.Error(codes.InvalidArgument, "to_email is required")
	}
	if req.GetOtpCode() == "" {
		return nil, status.Error(codes.InvalidArgument, "otp_code is required")
	}
	expFormatted := ""
	if ts := req.GetExpiresAt(); ts > 0 {
		expFormatted = time.Unix(ts, 0).UTC().Format("15:04 UTC on Jan 2, 2006")
	}
	vars := struct {
		FirstName          string
		OTPCode            string
		ExpiresAtFormatted string
	}{
		FirstName:          req.GetFirstName(),
		OTPCode:            req.GetOtpCode(),
		ExpiresAtFormatted: expFormatted,
	}
	id, err := handler.svc.Send(ctx, "password-reset", req.GetToEmail(), "TraveloHI password reset code", vars)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "send password reset email: %v", err)
	}
	return &pb.SendEmailResponse{Sent: true, MessageId: id}, nil
}

func (h *EmailHandler) SendLoginOtpEmail(ctx context.Context, req *pb.SendLoginOtpEmailRequest) (*pb.SendEmailResponse, error) {
	if req.GetToEmail() == "" {
		return nil, status.Error(codes.InvalidArgument, "to_email is required")
	}
	if req.GetOtpCode() == "" {
		return nil, status.Error(codes.InvalidArgument, "otp_code is required")
	}
	expFormatted := ""
	if ts := req.GetExpiresAt(); ts > 0 {
		expFormatted = time.Unix(ts, 0).UTC().Format("15:04 UTC on Jan 2, 2006")
	}
	vars := struct {
		FirstName          string
		OTPCode            string
		ExpiresAtFormatted string
	}{
		FirstName:          req.GetFirstName(),
		OTPCode:            req.GetOtpCode(),
		ExpiresAtFormatted: expFormatted,
	}
	id, err := h.svc.Send(ctx, "login-otp", req.GetToEmail(), "Your TraveloHI sign-in code", vars)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "send login otp email: %v", err)
	}
	return &pb.SendEmailResponse{Sent: true, MessageId: id}, nil
}

func (handler *EmailHandler) SendNewsLetter(ctx context.Context, req *pb.SendNewsletterRequest) (*pb.SendEmailResponse, error) {
	if req.GetToEmail() == "" {
		return nil, status.Error(codes.InvalidArgument, "to_email is required")
	}
	if req.GetSubject() == "" {
		return nil, status.Error(codes.InvalidArgument, "subject is required")
	}
	vars := struct {
		BodyHTML string
	}{
		BodyHTML: req.GetBodyHtml(),
	}
	id, err := handler.svc.Send(ctx, "newsletter", req.GetToEmail(), req.GetSubject(), vars)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "send newsletter: %v", err)
	}
	return &pb.SendEmailResponse{Sent: true, MessageId: id}, nil
}