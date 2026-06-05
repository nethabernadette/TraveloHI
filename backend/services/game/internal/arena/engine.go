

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


	GroundY float32 = 200

	MoveSpeed      float32 = 4 
	JumpVelocity   float32 = -12
	Gravity        float32 = 0.7
	AttackRange    float32 = 60
	AttackCooldown         = 250 * time.Millisecond


	LowKickDamage   int32 = 15
	FrontKickDamage int32 = 10
	
	
	AttackDamage int32 = FrontKickDamage


	WindupTicks  int32 = 4
	ActiveTicks  int32 = 4
	RecoverTicks int32 = 4
)


const (
	ActIdle      int32 = 0
	ActWalking   int32 = 1
	ActJumping   int32 = 2
	ActLowKick   int32 = 3
	ActFrontKick int32 = 4
	ActHitstun   int32 = 5
)


const (
	KindNone      int32 = 0
	KindLowKick   int32 = 1
	KindFrontKick int32 = 2
)

const StartingHP int32 = 100


type Player struct {
	UserID       string
	DisplayName  string


	Token        string
	Send         chan *pb.ServerFrame
	Done         chan struct{}
	lastAttackAt time.Time

	
	moveX      atomic.Int32
	moveY      atomic.Int32
	attack     atomic.Bool
	attackKind atomic.Int32 

	
	X        float32
	Y        float32
	VY       float32
	HP       int32
	Facing   int32
	OnGround bool


	ActionState       int32
	AttackKindActive  int32 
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


func (p *Player) SetAttackKind(kind int32) {
	if kind < 0 || kind > 2 {
		kind = 0
	}
	p.attackKind.Store(kind)
}


type Match struct {
	ID        string
	P1        *Player
	P2        *Player
	startedAt time.Time
	mu        sync.Mutex
	finished  bool
	winnerCh  chan string
}


type Result struct {
	WinnerUserID string
	Draw         bool
	EndedAt      time.Time
}

func NewMatch(id string, p1, p2 *Player) *Match {
	
	p1.X, p1.Y, p1.Facing = 200, GroundY, 1
	p2.X, p2.Y, p2.Facing = 600, GroundY, -1
	p1.VY, p2.VY = 0, 0
	p1.OnGround, p2.OnGround = true, true
	return &Match{ID: id, P1: p1, P2: p2, winnerCh: make(chan string, 1)}
}


func (m *Match) Run() Result {
	m.startedAt = time.Now().UTC()
	ticker := time.NewTicker(TickInterval)
	defer ticker.Stop()

	var tick int64
	deadline := m.startedAt.Add(MatchDuration)

	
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
	
	m.broadcastFinal(winner, draw)
	return Result{WinnerUserID: winner, Draw: draw, EndedAt: end}
}


func (m *Match) advance() {
	m.stepPlayer(m.P1, m.P2)
	m.stepPlayer(m.P2, m.P1)
	
	
	if m.P1.attackFramesLeft == 0 && m.P2.attackFramesLeft == 0 {
		if m.P1.X < m.P2.X {
			m.P1.Facing, m.P2.Facing = 1, -1
		} else {
			m.P1.Facing, m.P2.Facing = -1, 1
		}
	}
}


func (m *Match) stepPlayer(self, opp *Player) {
	
	if self.attackFramesLeft > 0 {
		self.attackFramesLeft--
		
		self.Attacking = self.attackFramesLeft > RecoverTicks &&
			self.attackFramesLeft <= ActiveTicks+RecoverTicks
		if self.attackFramesLeft == 0 {
			self.AttackKindActive = KindNone
			self.Attacking = false
		}
	}

	
	if self.attackFramesLeft == 0 {
		dx := float32(self.moveX.Load()) * MoveSpeed
		self.X = clamp(self.X+dx, WorldMinX, WorldMaxX-50)
	}

	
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


var winnerPrize int64 = 500

func WinnerPrize() int64           { return winnerPrize }
func SetWinnerPrize(amount int64)  { winnerPrize = amount }
