package handler

import (
	"context"

	"github.com/travelohi/backend/services/wallet/internal/domain"
	"github.com/travelohi/backend/services/wallet/internal/interceptor"
	commonpb "github.com/travelohi/backend/services/wallet/internal/pb/common"
	pb "github.com/travelohi/backend/services/wallet/internal/pb/wallet"
	"github.com/travelohi/backend/services/wallet/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type WalletHandler struct {
	pb.UnimplementedWalletServiceServer
	svc service.WalletService

	defaultCurrency string
}

func NewWalletHandler(svc service.WalletService, defaultCurrency string) *WalletHandler {
	if defaultCurrency == "" {
		defaultCurrency = "USD"
	}
	return &WalletHandler{svc: svc, defaultCurrency: defaultCurrency}
}

func (handler *WalletHandler) Ping(ctx context.Context, _ *commonpb.Empty) (*pb.PingResponse, error) {
	return &pb.PingResponse{Message: "pong from wallet-service"}, nil
}

func (handler *WalletHandler) GetBalance(ctx context.Context, _ *pb.GetBalanceRequest) (*pb.Balance, error) {
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	bal, err := handler.svc.GetBalance(ctx, uid, handler.defaultCurrency)
	if err != nil {
		return nil, err
	}
	return &pb.Balance{UserId: uid, Currency: handler.defaultCurrency, Amount: bal}, nil
}

func (handler *WalletHandler) GetLedger(ctx context.Context, req *pb.GetLedgerRequest) (*pb.LedgerPage, error) {
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	page := int(req.GetPage())
	pageSize := int(req.GetPageSize())
	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = 20
	}
	entries, total, err := handler.svc.GetLedger(ctx, uid, page, pageSize)
	if err != nil {
		return nil, err
	}
	out := &pb.LedgerPage{Page: int32(page), PageSize: int32(pageSize), Total: int32(total)}
	for i := range entries {
		out.Entries = append(out.Entries, entryToProto(&entries[i]))
	}
	return out, nil
}

func (handler *WalletHandler) GrantInitialBalance(ctx context.Context, req *pb.GrantInitialBalanceRequest) (*pb.LedgerEntry, error) {
	e, err := handler.svc.GrantInitialBalance(ctx, req.GetUserId(), req.GetAmount(), req.GetCurrency())
	if err != nil {
		return nil, err
	}
	return entryToProto(e), nil
}

func (handler *WalletHandler) RedeemCoupon(ctx context.Context, req *pb.RedeemCouponRequest) (*pb.LedgerEntry, error) {
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	e, err := handler.svc.RedeemCoupon(ctx, uid, req.GetCode())
	if err != nil {
		return nil, err
	}
	return entryToProto(e), nil
}

func (handler *WalletHandler) Debit(ctx context.Context, req *pb.DebitRequest) (*pb.LedgerEntry, error) {
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	e, err := handler.svc.Debit(ctx, service.MoveInput{
		UserID:         uid,
		Amount:         req.GetAmount(),
		Currency:       req.GetCurrency(),
		RefType:        refTypeToString(req.GetRefType()),
		RefID:          req.GetRefId(),
		IdempotencyKey: req.GetIdempotencyKey(),
		Reason:         req.GetReason(),
	})
	if err != nil {
		return nil, err
	}
	return entryToProto(e), nil
}

func (handler *WalletHandler) Credit(ctx context.Context, req *pb.CreditRequest) (*pb.LedgerEntry, error) {
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	e, err := handler.svc.Credit(ctx, service.MoveInput{
		UserID:         uid,
		Amount:         req.GetAmount(),
		Currency:       req.GetCurrency(),
		RefType:        refTypeToString(req.GetRefType()),
		RefID:          req.GetRefId(),
		IdempotencyKey: req.GetIdempotencyKey(),
		Reason:         req.GetReason(),
	})
	if err != nil {
		return nil, err
	}
	return entryToProto(e), nil
}

func entryToProto(entry *domain.LedgerEntry) *pb.LedgerEntry {
	return &pb.LedgerEntry{
		Id:             entry.ID,
		UserId:         entry.UserID,
		Kind:           kindToProto(entry.Kind),
		Amount:         entry.Amount,
		Currency:       entry.Currency,
		RefType:        refTypeFromString(entry.RefType),
		RefId:          entry.RefID,
		IdempotencyKey: entry.IdempotencyKey,
		Reason:         entry.Reason,
		CreatedAt:      entry.CreatedAt.Unix(),
	}
}

func kindToProto(kind string) pb.LedgerKind {
	switch kind {
	case "CREDIT":
		return pb.LedgerKind_CREDIT
	case "DEBIT":
		return pb.LedgerKind_DEBIT
	default:
		return pb.LedgerKind_LEDGER_KIND_UNSPECIFIED
	}
}

func refTypeToString(ref pb.LedgerRef) string {
	switch ref {
	case pb.LedgerRef_INITIAL_GRANT:
		return "INITIAL_GRANT"
	case pb.LedgerRef_COUPON:
		return "COUPON"
	case pb.LedgerRef_BOOKING:
		return "BOOKING"
	case pb.LedgerRef_PRIZE:
		return "PRIZE"
	case pb.LedgerRef_REFUND:
		return "REFUND"
	case pb.LedgerRef_ADJUSTMENT:
		return "ADJUSTMENT"
	default:
		return ""
	}
}

func refTypeFromString(text string) pb.LedgerRef {
	switch text {
	case "INITIAL_GRANT":
		return pb.LedgerRef_INITIAL_GRANT
	case "COUPON":
		return pb.LedgerRef_COUPON
	case "BOOKING":
		return pb.LedgerRef_BOOKING
	case "PRIZE":
		return pb.LedgerRef_PRIZE
	case "REFUND":
		return pb.LedgerRef_REFUND
	case "ADJUSTMENT":
		return pb.LedgerRef_ADJUSTMENT
	default:
		return pb.LedgerRef_LEDGER_REF_UNSPECIFIED
	}
}
