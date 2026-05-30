package handler

import (
	"context"
	"io"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/travelohi/backend/services/game/internal/domain"
	"github.com/travelohi/backend/services/game/internal/interceptor"
	commonpb "github.com/travelohi/backend/services/game/internal/pb/common"
	pb "github.com/travelohi/backend/services/game/internal/pb/game"
	walletpb "github.com/travelohi/backend/services/game/internal/pb/wallet"
	"github.com/travelohi/backend/services/game/internal/repository"
	"github.com/travelohi/backend/services/game/internal/arena"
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

// JoinRoom: bidi stream. Per-connection lifecycle:
//   1. Enforce rate limit + record a play attempt.
//   2. Send a WAITING_FOR_OPPONENT frame, then enqueue in the matchmaker.
//   3. When matched, start a reader goroutine that pumps client inputs into
//      the Player. The match-initiator side runs Match.Run; the other side
//      just consumes from p.Send.
//   4. On termination, persist match outcome + credit prize via wallet.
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

	// Tell the client they're waiting before we block on a partner.
	if err := stream.Send(&pb.ServerFrame{Payload: &pb.ServerFrame_State{State: &pb.GameState{
		Phase: pb.MatchPhase_WAITING_FOR_OPPONENT,
	}}}); err != nil {
		return err
	}

	// Reader goroutine pumps incoming inputs into the player's atomic state.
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

	// Writer goroutine sends frames from player.Send to the client.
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

	// Wait for matchmaker.
	partner, initiator, cancelled := h.mm.Enqueue(player)
	if cancelled {
		close(player.Send)
		<-writerErr
		return nil
	}

	// Only the initiator owns the Match struct + runs the loop. The partner
	// just blocks on its writer goroutine, which terminates when player.Send
	// is closed by the initiator at match end.
	if initiator {
		// Release the room slot when this match finishes — any third+ player
		// blocked in Enqueue can now proceed. Use defer so a panic in
		// match.Run() still unblocks the queue.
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
		// Both Send chans are closed here — the partner-side handler will see
		// its writer goroutine drain and exit, releasing its stream.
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

	// Both sides wait for their writer goroutine to drain.
	<-writerErr
	return nil
}

func (h *GameHandler) creditWinner(ctx context.Context, userID, matchID string, amount int64) {
	if h.wallet == nil || userID == "" || amount <= 0 {
		return
	}
	// We use the *match-initiator's* token (the current ctx) to call wallet.
	// In our test rig that's fine because both players share the same wallet
	// instance; for two distinct admins this'd warrant a server-to-server
	// service token.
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

// Unused, but exposes io.EOF for the reader loop's compile completeness.
var _ = io.EOF
