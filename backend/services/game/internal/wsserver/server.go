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
	"github.com/travelohi/backend/services/game/internal/arena"
	"github.com/travelohi/backend/services/game/internal/domain"
	authpb "github.com/travelohi/backend/services/game/internal/pb/auth"
	pb "github.com/travelohi/backend/services/game/internal/pb/game"
	walletpb "github.com/travelohi/backend/services/game/internal/pb/wallet"
	"github.com/travelohi/backend/services/game/internal/repository"
	"google.golang.org/grpc/metadata"
)

// Deps mirrors what the gRPC handler needs. The matchmaker is **the same
// instance** as the gRPC handler's so single-room enforcement spans both
// transports (admin testing via grpcurl + browser playing over WS share one
// active match).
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
			WriteBufferSize: 2048, // state frames are larger than chat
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
	displayName := res.GetUserId() // we don't fetch the profile here; the client renders the bare userId. Production would resolve via user-service.

	// Rate-limit check (3 plays per 10 min, DB-backed). The gRPC handler
	// runs the same check; sharing the repo means both transports respect
	// the same per-user budget.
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
	// Stash the player's bearer so the match initiator can forward the
	// winner's token to wallet-service for the prize credit.
	player.Token = token
	defer close(player.Done)

	// Send the waiting frame so the UI can show "Waiting for opponent" vs
	// "Waiting for room" before any pairing happens.
	busy, hasWaiting := s.deps.Matchmaker.Status()
	state := "waiting_for_opponent"
	if busy {
		state = "waiting_for_room"
	} else if hasWaiting {
		// Someone else parked; we're about to become the second arrival and
		// the match starts immediately. Skip the waiting frame.
		state = ""
	}
	if state != "" {
		_ = conn.SetWriteDeadline(time.Now().Add(writeDeadline))
		if err := conn.WriteJSON(ServerFrame{Kind: "waiting", State: state}); err != nil {
			return err
		}
	}

	// Reader goroutine pumps client inputs into the player. Closes on socket
	// disconnect so the matchmaker can clear our slot via player.Done.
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
				// Attack-kind comes in as a string for forward-compat
				// (older servers ignore the field).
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

	// Pair via the single-room matchmaker. Blocks until matched or socket
	// closes (which fires player.Done via the deferred close above).
	partner, initiator, cancelled := s.deps.Matchmaker.Enqueue(player)
	if cancelled {
		return nil
	}

	// Announce match found.
	youP1 := initiator
	you := snapshotFromPlayer(player)
	opp := snapshotFromPlayer(partner)
	matchID := newMatchID()
	if err := s.writeFrame(conn, ServerFrame{
		Kind: "matchFound", MatchID: matchID, YouAreP1: youP1, You: you, Opponent: opp,
	}); err != nil {
		return err
	}

	// Writer goroutine: translate arena ServerFrames into JSON state frames.
	// The initiator owns Match.Run; both sides consume frames off player.Send.
	// We read the *latest* state directly from the arena.Player structs so
	// new fields (ActionState, OnGround, AttackKind) propagate without
	// touching the legacy proto.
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
		// Release the room slot when this match finishes.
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
			// Credit the winner's HI-Wallet over the WS flow. wallet.Credit
			// derives the user from the bearer, so we forward the WINNER's
			// own token (player or partner) — not the initiator's. Idempotency
			// key = match_id makes a retry safe.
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

	// Record the play log for rate-limit accounting.
	if err := s.deps.PlayLogs.Record(ctx, uid); err != nil {
		s.deps.Logger.Warn("play log insert failed", "err", err)
	}

	// Wait for either side to disconnect.
	select {
	case err := <-writeErr:
		return err
	case <-readErr:
		return nil
	}
}

// actionStateName maps the arena FSM constants to their wire names.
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

// snapshotFromPlayer captures the *current* state of a Player for the
// matchFound frame and every subsequent state frame. Reading directly from
// the Player struct (instead of the legacy pb.PlayerState) lets us surface
// the new ActionState / AttackKind / OnGround fields without regenerating
// proto.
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

// translateGameFrame converts an arena fan-out frame into a WS JSON frame.
// We use the *arena.Player pointers as the source of truth for per-player
// state — the proto carries match-level fields (tick / remaining / phase /
// winner / prize) which doesn't change shape.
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

// checkRateLimit enforces 3 plays per 10 minutes per user via the DB-backed
// play_logs table — same accounting the gRPC handler uses.
func (s *Server) checkRateLimit(ctx context.Context, userID string) error {
	const (
		window = 10 * time.Minute
		max    = 3
	)
	since := time.Now().UTC().Add(-window)
	n, err := s.deps.PlayLogs.CountSince(ctx, userID, since)
	if err != nil {
		// On DB failure we open the gate — the gRPC handler does the same so
		// transient Postgres hiccups don't block all play.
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

// creditPrize credits the winner's HI-Wallet with the match prize. It forwards
// the winner's own bearer token (wallet.Credit reads the user from the token,
// not from the request). Idempotency key = match_id so a retry can't
// double-credit. Best-effort: a wallet hiccup must not crash the match flow.
//
// We use a FRESH background context (not the request ctx): when the initiator
// is the one who disconnected, its request ctx is already cancelled, but the
// winner is the OTHER player and still deserves the prize.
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

// Silence unused-import warning if the package ever stops using encoding/json.
var _ = json.Marshal
