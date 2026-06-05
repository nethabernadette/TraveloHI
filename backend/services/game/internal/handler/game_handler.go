package handler

import (
	"context"
	"io"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/travelohi/services/game/internal/arena"
	"github.com/travelohi/services/game/internal/domain"
	"github.com/travelohi/services/game/internal/interceptor"
	commonpb "github.com/travelohi/services/game/internal/pb/common"
	pb "github.com/travelohi/services/game/internal/pb/game"
	walletpb "github.com/travelohi/services/game/internal/pb/wallet"
	"github.com/travelohi/services/game/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	RateLimitWindow = 10 * time.Minute
	RateLimitMax    = 3
)

type GameHandler struct {
	pb.UnimplementedGameServiceServer
	matches  repository.MatchRepository
	plays    repository.PlayLogRepository
	mm       *arena.Matchmaker
	wallet   walletpb.WalletServiceClient
	logger   *slog.Logger
}

func NewGameHandler(matches repository.MatchRepository, plays repository.PlayLogRepository, mm *arena.Matchmaker, wallet walletpb.WalletServiceClient, logger *slog.Logger) *GameHandler {
	return &GameHandler{matches: matches, plays: plays, mm: mm, wallet: wallet, logger: logger}
}

func (h *GameHandler) Ping(ctx context.Context, _ *commonpb.Empty) (*pb.PingResponse, error) {
	return &pb.PingResponse{Message: "pong from game-service"}, nil
}

func (h *GameHandler) GetRateLimit(ctx context.Context, _ *commonpb.Empty) (*pb.RateLimitInfo, error) {
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	since := time.Now().UTC().Add(-RateLimitWindow)
	n, err := h.plays.CountSince(ctx, uid, since)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &pb.RateLimitInfo{
		PlaysInWindow: int32(n),
		Limit:         RateLimitMax,
		WindowSeconds: int64(RateLimitWindow / time.Second),
	}, nil
}


func (h *GameHandler) JoinRoom(stream pb.GameService_JoinRoomServer) error {
	ctx := stream.Context()
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return status.Error(codes.Unauthenticated, "missing user context")
	}

	since := time.Now().UTC().Add(-RateLimitWindow)
	if n, err := h.plays.CountSince(ctx, uid, since); err != nil {
		return status.Error(codes.Internal, err.Error())
	} else if n >= RateLimitMax {
		return status.Errorf(codes.ResourceExhausted, "rate limit: %d plays in last %s", n, RateLimitWindow)
	}
	if err := h.plays.Record(ctx, uid); err != nil {
		h.logger.Warn("play log insert failed", "err", err)
	}

	player := arena.NewPlayer(uid, "")

	
	if err := stream.Send(&pb.ServerFrame{Payload: &pb.ServerFrame_State{State: &pb.GameState{
		Phase: pb.MatchPhase_WAITING_FOR_OPPONENT,
	}}}); err != nil {
		return err
	}

	
	go func() {
		defer close(player.Done)
		for {
			f, err := stream.Recv()
			if err != nil {
				return
			}
			if in := f.GetInput(); in != nil {
				player.SetInput(in.GetMoveX(), in.GetMoveY(), in.GetAttack())
			}
		}
	}()

	
	writerErr := make(chan error, 1)
	go func() {
		for f := range player.Send {
			if err := stream.Send(f); err != nil {
				writerErr <- err
				return
			}
		}
		writerErr <- nil
	}()

	
	partner, initiator, cancelled := h.mm.Enqueue(player)
	if cancelled {
		close(player.Send)
		<-writerErr
		return nil
	}


	if initiator {


		defer h.mm.MarkMatchEnded()

		match := arena.NewMatch(newMatchID(), player, partner)
		matchID := match.ID
		if err := h.matches.Create(ctx, &domain.Match{
			ID:        match.ID,
			Player1ID: player.UserID,
			Player2ID: partner.UserID,
			Status:    "IN_PROGRESS",
			StartedAt: time.Now().UTC(),
		}); err != nil {
			h.logger.Warn("match create failed", "err", err)
		}
		result := match.Run()
		
		
		close(player.Send)
		close(partner.Send)

		st := "FINISHED"
		prize := int64(0)
		if result.Draw {
			st = "DRAW"
		} else if result.WinnerUserID != "" {
			prize = arena.WinnerPrize()
			h.creditWinner(ctx, result.WinnerUserID, matchID, prize)
		}
		if err := h.matches.Finish(ctx, matchID, result.WinnerUserID, st, prize, result.EndedAt); err != nil {
			h.logger.Warn("match finish failed", "err", err)
		}
	}

	
	<-writerErr
	return nil
}

func (h *GameHandler) creditWinner(ctx context.Context, userID, matchID string, amount int64) {
	if h.wallet == nil || userID == "" || amount <= 0 {
		return
	}


	_, err := h.wallet.Credit(interceptor.Forward(ctx), &walletpb.CreditRequest{
		UserId:         userID,
		Amount:         amount,
		Currency:       "USD",
		RefType:        walletpb.LedgerRef_PRIZE,
		RefId:          matchID,
		IdempotencyKey: "game-prize:" + matchID,
		Reason:         "Game KO prize",
	})
	if err != nil {
		h.logger.Warn("wallet credit failed", "err", err, "match", matchID, "user", userID)
	}
}

func newMatchID() string {
	return uuid.NewString()
}


var _ = io.EOF
