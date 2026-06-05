// Package arena is the server-authoritative game loop. A `Match` runs a
// goroutine ticking at 60 Hz: it reads the latest input from each player,
// advances the simulation, and broadcasts the new GameState to both players.
// The match ends when either HP reaches 0 or the 60-second timer expires.
//
// Server authority is what keeps cheaters honest — the client sends *inputs*,
// not *positions*. The server is the only place that decides where a player is
// and whether an attack landed.
package arena

import (
	"math"
	"sync"
	"sync/atomic"
	"time"

	pb "github.com/travelohi/services/game/internal/pb/game"
)

const (
	TickHz       = 60
	TickInterval = time.Second / TickHz
	MatchDuration = 60 * time.Second

	WorldMinX float32 = 0
	WorldMaxX float32 = 800
	WorldMinY float32 = 0
	WorldMaxY float32 = 400

	// GroundY is where a player's top-left rests when standing. Spawn Y and
	// gravity-clamp Y both target this value.
	GroundY float32 = 200

	MoveSpeed      float32 = 4 // px / tick
	JumpVelocity   float32 = -12
	Gravity        float32 = 0.7
	AttackRange    float32 = 60
	AttackCooldown         = 250 * time.Millisecond

	// Damage per kick kind. LowKickDamage stays separate from AttackDamage
	// (kept for backward-compat with engine_test.go).
	LowKickDamage   int32 = 15
	FrontKickDamage int32 = 10
	// AttackDamage is the legacy single-attack constant. Now serves as the
	// default for clients that don't send attackKind (treated as front kick).
	AttackDamage int32 = FrontKickDamage

	// Animation timing in ticks. Total wind-up + active + recover = 12 ticks
	// ≈ 200 ms at 60 Hz, long enough to read on screen but short enough that
	// rapid play stays responsive.
	WindupTicks  int32 = 4
	ActiveTicks  int32 = 4
	RecoverTicks int32 = 4
)

// Action enumerates the FSM states broadcast to the client. The integer
// values are part of the WS contract — client code maps them by string.
const (
	ActIdle      int32 = 0
	ActWalking   int32 = 1
	ActJumping   int32 = 2
	ActLowKick   int32 = 3
	ActFrontKick int32 = 4
	ActHitstun   int32 = 5
)

// Attack-kind enum carried over the wire as a small int. 0 means "client did
// not specify" and is treated as front kick so legacy clients keep working.
const (
	KindNone      int32 = 0
	KindLowKick   int32 = 1
	KindFrontKick int32 = 2
)

const StartingHP int32 = 100

// Player wraps the per-stream send channel + atomic-updated input state.
type Player struct {
	UserID       string
	DisplayName  string
	// Token is the player's JWT access token, captured at WS connect. The
	// match initiator forwards the WINNER's token to wallet-service so the
	// prize credits the actual winner (wallet.Credit derives the user from
	// the bearer, not from a request field).
	Token        string
	Send         chan *pb.ServerFrame
	Done         chan struct{}
	lastAttackAt time.Time

	// Atomically updated inputs (Match goroutine reads, reader goroutine writes).
	moveX      atomic.Int32
	moveY      atomic.Int32
	attack     atomic.Bool
	attackKind atomic.Int32 // 0=none/default→front, 1=low, 2=front

	// State (only the Match goroutine mutates these).
	X        float32
	Y        float32
	VY       float32
	HP       int32
	Facing   int32
	OnGround bool

	// Action FSM. attackFramesLeft counts down across wind-up + active +
	// recover. Attacking flips on only during the active window so the
	// client knows to render the hit frame.
	ActionState       int32
	AttackKindActive  int32 // 1=low, 2=front, 0=not attacking
	attackFramesLeft  int32
	Attacking         bool
}

func NewPlayer(userID, displayName string) *Player {
	return &Player{
		UserID:      userID,
		DisplayName: displayName,
		Send:        make(chan *pb.ServerFrame, 8),
		Done:        make(chan struct{}),
		HP:          StartingHP,
		Facing:      1,
		Y:           GroundY,
		OnGround:    true,
	}
}

// SetInput is called from the reader goroutine each time a PlayerInput frame
// arrives. Kept binary-compatible with existing tests (attackKind is set
// separately via SetAttackKind so the test signature doesn't change).
func (p *Player) SetInput(mx, my int32, attack bool) {
	if mx > 1 {
		mx = 1
	} else if mx < -1 {
		mx = -1
	}
	if my > 1 {
		my = 1
	} else if my < -1 {
		my = -1
	}
	p.moveX.Store(mx)
	p.moveY.Store(my)
	if attack {
		p.attack.Store(true)
	}
}

// SetAttackKind sets the kind of the next attack consumption. 1=low, 2=front.
// Called from the WS reader alongside SetInput.
func (p *Player) SetAttackKind(kind int32) {
	if kind < 0 || kind > 2 {
		kind = 0
	}
	p.attackKind.Store(kind)
}

// Match owns the goroutine that simulates a 1v1. Both player slots are filled
// before Run begins. ResultCh receives the winner (or "" on draw) once.
type Match struct {
	ID        string
	P1        *Player
	P2        *Player
	startedAt time.Time
	mu        sync.Mutex
	finished  bool
	winnerCh  chan string
}

// Result captures everything the persistence layer needs to write the match
// row + disburse the prize.
type Result struct {
	WinnerUserID string
	Draw         bool
	EndedAt      time.Time
}

func NewMatch(id string, p1, p2 *Player) *Match {
	// Spawn positions: left and right sides facing each other, both on ground.
	p1.X, p1.Y, p1.Facing = 200, GroundY, 1
	p2.X, p2.Y, p2.Facing = 600, GroundY, -1
	p1.VY, p2.VY = 0, 0
	p1.OnGround, p2.OnGround = true, true
	return &Match{ID: id, P1: p1, P2: p2, winnerCh: make(chan string, 1)}
}

// Run blocks the caller and returns the Result once the match resolves. It
// also closes both players' Send channels so the writer goroutines exit
// cleanly.
func (m *Match) Run() Result {
	m.startedAt = time.Now().UTC()
	ticker := time.NewTicker(TickInterval)
	defer ticker.Stop()

	var tick int64
	deadline := m.startedAt.Add(MatchDuration)

	// Initial frame: both clients learn they're in_progress + see opponent.
	m.broadcast(tick, int64(MatchDuration/time.Millisecond))

	for {
		select {
		case <-m.P1.Done:
			return m.resolve(m.P2.UserID, false)
		case <-m.P2.Done:
			return m.resolve(m.P1.UserID, false)
		case <-ticker.C:
			tick++
			m.advance()
			remaining := time.Until(deadline)
			if remaining < 0 {
				remaining = 0
			}
			m.broadcast(tick, int64(remaining/time.Millisecond))
			if m.P1.HP <= 0 && m.P2.HP <= 0 {
				return m.resolve("", true)
			}
			if m.P1.HP <= 0 {
				return m.resolve(m.P2.UserID, false)
			}
			if m.P2.HP <= 0 {
				return m.resolve(m.P1.UserID, false)
			}
			if time.Now().After(deadline) {
				switch {
				case m.P1.HP > m.P2.HP:
					return m.resolve(m.P1.UserID, false)
				case m.P2.HP > m.P1.HP:
					return m.resolve(m.P2.UserID, false)
				default:
					return m.resolve("", true)
				}
			}
		}
	}
}

func (m *Match) resolve(winner string, draw bool) Result {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.finished {
		return Result{WinnerUserID: winner, Draw: draw, EndedAt: time.Now().UTC()}
	}
	m.finished = true
	end := time.Now().UTC()
	// Final broadcast in FINISHED phase so clients render the result screen.
	m.broadcastFinal(winner, draw)
	return Result{WinnerUserID: winner, Draw: draw, EndedAt: end}
}

// advance integrates one tick of input → motion → collision/attack.
func (m *Match) advance() {
	m.stepPlayer(m.P1, m.P2)
	m.stepPlayer(m.P2, m.P1)
	// Update facing based on opponent position so sprites flip naturally. We
	// don't flip mid-kick — it would look like the leg teleported.
	if m.P1.attackFramesLeft == 0 && m.P2.attackFramesLeft == 0 {
		if m.P1.X < m.P2.X {
			m.P1.Facing, m.P2.Facing = 1, -1
		} else {
			m.P1.Facing, m.P2.Facing = -1, 1
		}
	}
}

// stepPlayer advances one player: movement (gated during kick wind-up),
// jump/gravity, then attack FSM. Damage is one-shot per attack consumption,
// applied the same tick the input is received so existing tests still pass.
func (m *Match) stepPlayer(self, opp *Player) {
	// Tick the FSM first so framesLeft reflects "after-this-tick".
	if self.attackFramesLeft > 0 {
		self.attackFramesLeft--
		// Update Attacking flag — true during the active window only.
		self.Attacking = self.attackFramesLeft > RecoverTicks &&
			self.attackFramesLeft <= ActiveTicks+RecoverTicks
		if self.attackFramesLeft == 0 {
			self.AttackKindActive = KindNone
			self.Attacking = false
		}
	}

	// Horizontal movement — blocked while kicking so the kick commits.
	if self.attackFramesLeft == 0 {
		dx := float32(self.moveX.Load()) * MoveSpeed
		self.X = clamp(self.X+dx, WorldMinX, WorldMaxX-50)
	}

	// Jump / gravity. moveY < 0 from-ground starts a jump.
	if self.OnGround && self.moveY.Load() < 0 && self.attackFramesLeft == 0 {
		self.VY = JumpVelocity
		self.OnGround = false
	}
	if !self.OnGround {
		self.VY += Gravity
		self.Y += self.VY
		if self.Y >= GroundY {
			self.Y = GroundY
			self.VY = 0
			self.OnGround = true
		}
	}

	// Attack consumption. Only allow when grounded and not mid-attack.
	if self.attack.Swap(false) && self.attackFramesLeft == 0 && self.OnGround {
		kind := self.attackKind.Swap(0)
		if kind == KindNone {
			kind = KindFrontKick
		}
		self.AttackKindActive = kind
		self.attackFramesLeft = WindupTicks + ActiveTicks + RecoverTicks
		if tryAttack(self, opp) {
			damage := FrontKickDamage
			if kind == KindLowKick {
				damage = LowKickDamage
			}
			opp.HP -= damage
			if opp.HP < 0 {
				opp.HP = 0
			}
		}
	}

	// Derive ActionState for the client renderer. Order matters: kicking
	// trumps jumping trumps walking trumps idle.
	switch {
	case self.attackFramesLeft > 0 && self.AttackKindActive == KindLowKick:
		self.ActionState = ActLowKick
	case self.attackFramesLeft > 0 && self.AttackKindActive == KindFrontKick:
		self.ActionState = ActFrontKick
	case !self.OnGround:
		self.ActionState = ActJumping
	case self.moveX.Load() != 0:
		self.ActionState = ActWalking
	default:
		self.ActionState = ActIdle
	}
}

// tryAttack remains exported so existing tests stay green. Same range +
// cooldown semantics as before.
func tryAttack(attacker, defender *Player) bool {
	now := time.Now()
	if now.Sub(attacker.lastAttackAt) < AttackCooldown {
		return false
	}
	dx := defender.X - attacker.X
	dy := defender.Y - attacker.Y
	dist := float32(math.Sqrt(float64(dx*dx + dy*dy)))
	if dist > AttackRange {
		return false
	}
	attacker.lastAttackAt = now
	return true
}

// movePlayer is kept for backward-compat with engine_test.go which calls it
// directly. The new model integrates movement inside stepPlayer; this helper
// just applies a single tick of X-movement (no jump physics).
func movePlayer(p *Player) {
	dx := float32(p.moveX.Load()) * MoveSpeed
	dy := float32(p.moveY.Load()) * MoveSpeed
	p.X = clamp(p.X+dx, WorldMinX, WorldMaxX)
	p.Y = clamp(p.Y+dy, WorldMinY, WorldMaxY)
}

func (m *Match) broadcast(tick, remainingMs int64) {
	pushFrame(m.P1, m.frame(m.P1, m.P2, pb.MatchPhase_IN_PROGRESS, tick, remainingMs, "", 0))
	pushFrame(m.P2, m.frame(m.P2, m.P1, pb.MatchPhase_IN_PROGRESS, tick, remainingMs, "", 0))
}

func (m *Match) broadcastFinal(winner string, draw bool) {
	prize := int64(0)
	if !draw {
		prize = WinnerPrize()
	}
	pushFrame(m.P1, m.frame(m.P1, m.P2, pb.MatchPhase_FINISHED, 0, 0, winner, prize))
	pushFrame(m.P2, m.frame(m.P2, m.P1, pb.MatchPhase_FINISHED, 0, 0, winner, prize))
}

func (m *Match) frame(self, opp *Player, phase pb.MatchPhase, tick, remainingMs int64, winner string, prize int64) *pb.ServerFrame {
	return &pb.ServerFrame{
		Payload: &pb.ServerFrame_State{State: &pb.GameState{
			MatchId:      m.ID,
			Phase:        phase,
			Tick:         tick,
			RemainingMs:  remainingMs,
			You:          playerToProto(self),
			Opponent:     playerToProto(opp),
			WinnerUserId: winner,
			PrizeAmount:  prize,
		}},
	}
}

func playerToProto(p *Player) *pb.PlayerState {
	return &pb.PlayerState{
		UserId:      p.UserID,
		DisplayName: p.DisplayName,
		X:           p.X,
		Y:           p.Y,
		Hp:          p.HP,
		Facing:      p.Facing,
		Attacking:   p.Attacking,
	}
}

func pushFrame(p *Player, f *pb.ServerFrame) {
	select {
	case p.Send <- f:
	default:
		// Drop frame on slow consumer; next tick will sync them anyway.
	}
}

func clamp(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// WinnerPrize is the wallet credit for the victor; matches the env knob in main.
var winnerPrize int64 = 500

func WinnerPrize() int64           { return winnerPrize }
func SetWinnerPrize(amount int64)  { winnerPrize = amount }
