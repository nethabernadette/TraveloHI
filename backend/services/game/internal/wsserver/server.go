package wsserver

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/travelohi/services/game/internal/arena"
	"github.com/travelohi/services/game/internal/domain"
	authpb "github.com/travelohi/services/game/internal/pb/auth"
	pb "github.com/travelohi/services/game/internal/pb/game"
	walletpb "github.com/travelohi/services/game/internal/pb/wallet"
	"github.com/travelohi/services/game/internal/repository"
	"google.golang.org/grpc/metadata"
)


type Deps struct {
	AuthClient   authpb.AuthServiceClient
	WalletClient walletpb.WalletServiceClient
	Matchmaker   *arena.Matchmaker
	Matches      repository.MatchRepository
	PlayLogs     repository.PlayLogRepository
	Logger       *slog.Logger
}

type Server struct {
	deps     Deps
	upgrader websocket.Upgrader
}

const writeDeadline = 5 * time.Second

func New(deps Deps) *Server {
	return &Server{
		deps: deps,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 2048, 
			CheckOrigin:     func(r *http.Request) bool { return true },
		},
	}
}

func (s *Server) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/ws/game", s.handleGame)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	return mux
}

func (s *Server) handleGame(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		http.Error(w, "missing token", http.StatusUnauthorized)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	res, err := s.deps.AuthClient.ValidateToken(ctx, &authpb.ValidateTokenRequest{AccessToken: token})
	if err != nil {
		http.Error(w, "auth validate failed", http.StatusUnauthorized)
		return
	}
	if !res.GetValid() {
		http.Error(w, "invalid token: "+res.GetReason(), http.StatusUnauthorized)
		return
	}
	uid := res.GetUserId()
	displayName := res.GetUserId() 


	if err := s.checkRateLimit(r.Context(), uid); err != nil {
		http.Error(w, err.Error(), http.StatusTooManyRequests)
		return
	}

	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer func() { _ = conn.Close() }()

	if err := s.runSocket(r.Context(), conn, uid, displayName, token); err != nil && !errors.Is(err, context.Canceled) {
		s.deps.Logger.Debug("ws game closed", "uid", uid, "err", err)
	}
}

func (s *Server) runSocket(ctx context.Context, conn *websocket.Conn, uid, displayName, token string) error {
	player := arena.NewPlayer(uid, displayName)
	
	
	player.Token = token
	defer close(player.Done)


	busy, hasWaiting := s.deps.Matchmaker.Status()
	state := "waiting_for_opponent"
	if busy {
		state = "waiting_for_room"
	} else if hasWaiting {
		
		
		state = ""
	}
	if state != "" {
		_ = conn.SetWriteDeadline(time.Now().Add(writeDeadline))
		if err := conn.WriteJSON(ServerFrame{Kind: "waiting", State: state}); err != nil {
			return err
		}
	}


	readErr := make(chan error, 1)
	go func() {
		for {
			var cf ClientFrame
			if err := conn.ReadJSON(&cf); err != nil {
				readErr <- err
				return
			}
			switch cf.Kind {
			case "input":
				player.SetInput(cf.MoveX, cf.MoveY, cf.Attack)
				
				
				switch cf.AttackKind {
				case "low_kick":
					player.SetAttackKind(arena.KindLowKick)
				case "front_kick":
					player.SetAttackKind(arena.KindFrontKick)
				}
			case "forfeit":
				readErr <- nil
				return
			}
		}
	}()


	partner, initiator, cancelled := s.deps.Matchmaker.Enqueue(player)
	if cancelled {
		return nil
	}

	
	youP1 := initiator
	you := snapshotFromPlayer(player)
	opp := snapshotFromPlayer(partner)
	matchID := newMatchID()
	if err := s.writeFrame(conn, ServerFrame{
		Kind: "matchFound", MatchID: matchID, YouAreP1: youP1, You: you, Opponent: opp,
	}); err != nil {
		return err
	}


	writeErr := make(chan error, 1)
	go func() {
		for frame := range player.Send {
			out, ok := translateGameFrame(frame, player, partner)
			if !ok {
				continue
			}
			if err := s.writeFrame(conn, out); err != nil {
				writeErr <- err
				return
			}
			if out.Kind == "over" {
				writeErr <- nil
				return
			}
		}
		writeErr <- nil
	}()

	if initiator {
		
		defer s.deps.Matchmaker.MarkMatchEnded()

		match := arena.NewMatch(matchID, player, partner)
		if err := s.deps.Matches.Create(ctx, &domain.Match{
			ID:        match.ID,
			Player1ID: player.UserID,
			Player2ID: partner.UserID,
			Status:    "IN_PROGRESS",
			StartedAt: time.Now().UTC(),
		}); err != nil {
			s.deps.Logger.Warn("match create failed", "err", err)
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


			winner := player
			if result.WinnerUserID == partner.UserID {
				winner = partner
			}
			s.creditPrize(ctx, winner.Token, match.ID, prize)
		}
		if err := s.deps.Matches.Finish(ctx, match.ID, result.WinnerUserID, st, prize, result.EndedAt); err != nil {
			s.deps.Logger.Warn("match finish failed", "err", err)
		}
	}

	
	if err := s.deps.PlayLogs.Record(ctx, uid); err != nil {
		s.deps.Logger.Warn("play log insert failed", "err", err)
	}

	
	select {
	case err := <-writeErr:
		return err
	case <-readErr:
		return nil
	}
}


func actionStateName(s int32) string {
	switch s {
	case arena.ActWalking:
		return "walking"
	case arena.ActJumping:
		return "jumping"
	case arena.ActLowKick:
		return "low_kick"
	case arena.ActFrontKick:
		return "front_kick"
	case arena.ActHitstun:
		return "hitstun"
	default:
		return "idle"
	}
}

func attackKindName(k int32) string {
	switch k {
	case arena.KindLowKick:
		return "low_kick"
	case arena.KindFrontKick:
		return "front_kick"
	default:
		return ""
	}
}


func snapshotFromPlayer(p *arena.Player) *PlayerSnapshot {
	if p == nil {
		return nil
	}
	return &PlayerSnapshot{
		UserID:      p.UserID,
		DisplayName: p.DisplayName,
		X:           p.X,
		Y:           p.Y,
		HP:          p.HP,
		Facing:      p.Facing,
		Attacking:   p.Attacking,
		ActionState: actionStateName(p.ActionState),
		AttackKind:  attackKindName(p.AttackKindActive),
		OnGround:    p.OnGround,
	}
}


func translateGameFrame(f *pb.ServerFrame, self, opp *arena.Player) (ServerFrame, bool) {
	if f == nil {
		return ServerFrame{}, false
	}
	state := f.GetState()
	if state == nil {
		return ServerFrame{}, false
	}
	phase := state.GetPhase().String()
	if state.GetPhase() == pb.MatchPhase_FINISHED {
		return ServerFrame{
			Kind:         "over",
			MatchID:      state.GetMatchId(),
			WinnerUserID: state.GetWinnerUserId(),
			Draw:         state.GetWinnerUserId() == "",
			PrizeAmount:  state.GetPrizeAmount(),
		}, true
	}
	return ServerFrame{
		Kind:        "state",
		Frame:       state.GetTick(),
		RemainingMs: state.GetRemainingMs(),
		Phase:       phase,
		You:         snapshotFromPlayer(self),
		Opponent:    snapshotFromPlayer(opp),
	}, true
}

func (s *Server) writeFrame(conn *websocket.Conn, frame ServerFrame) error {
	_ = conn.SetWriteDeadline(time.Now().Add(writeDeadline))
	return conn.WriteJSON(frame)
}


func (s *Server) checkRateLimit(ctx context.Context, userID string) error {
	const (
		window = 10 * time.Minute
		max    = 3
	)
	since := time.Now().UTC().Add(-window)
	n, err := s.deps.PlayLogs.CountSince(ctx, userID, since)
	if err != nil {
		
		
		return nil
	}
	if n >= max {
		return errors.New("rate_limited: too many recent plays")
	}
	return nil
}

func newMatchID() string {
	return uuid.NewString()
}


func (s *Server) creditPrize(_ context.Context, winnerToken, matchID string, amount int64) {
	if s.deps.WalletClient == nil || winnerToken == "" || amount <= 0 {
		if amount > 0 {
			s.deps.Logger.Warn("prize not credited: wallet unavailable or missing token", "match", matchID)
		}
		return
	}
	bg, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	outCtx := metadata.AppendToOutgoingContext(bg, "authorization", "Bearer "+winnerToken)
	if _, err := s.deps.WalletClient.Credit(outCtx, &walletpb.CreditRequest{
		Amount:         amount,
		Currency:       "USD",
		RefType:        walletpb.LedgerRef_PRIZE,
		RefId:          matchID,
		IdempotencyKey: "game-prize:" + matchID,
		Reason:         "Game KO prize",
	}); err != nil {
		s.deps.Logger.Warn("wallet credit failed", "err", err, "match", matchID)
	} else {
		s.deps.Logger.Info("prize credited", "match", matchID, "amount", amount)
	}
}


var _ = json.Marshal
