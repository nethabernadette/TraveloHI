package arena

import (
	"testing"
	"time"
)

func TestClamp(t *testing.T) {
	if got := clamp(50, 0, 100); got != 50 {
		t.Errorf("inside range: clamp(50,0,100) = %v", got)
	}
	if got := clamp(-5, 0, 100); got != 0 {
		t.Errorf("below lo: clamp(-5,0,100) = %v", got)
	}
	if got := clamp(200, 0, 100); got != 100 {
		t.Errorf("above hi: clamp(200,0,100) = %v", got)
	}
}

func TestSetInput_ClampsAxes(t *testing.T) {
	p := NewPlayer("u1", "Alice")
	p.SetInput(99, -99, true)
	if got := p.moveX.Load(); got != 1 {
		t.Errorf("moveX clamped to 1, got %d", got)
	}
	if got := p.moveY.Load(); got != -1 {
		t.Errorf("moveY clamped to -1, got %d", got)
	}
	if !p.attack.Load() {
		t.Error("attack flag should be set")
	}
}

func TestMovePlayer_RespectsWorldBounds(t *testing.T) {
	p := NewPlayer("u1", "Alice")
	p.X = WorldMaxX - 1
	p.SetInput(1, 0, false)
	movePlayer(p)
	if p.X != WorldMaxX {
		t.Errorf("X should clamp to WorldMaxX=%v, got %v", WorldMaxX, p.X)
	}
}

func TestTryAttack_OutOfRangeRejected(t *testing.T) {
	a := NewPlayer("a", "A")
	b := NewPlayer("b", "B")
	a.X, a.Y = 0, 0
	b.X, b.Y = AttackRange+10, 0 // out of range
	if tryAttack(a, b) {
		t.Errorf("attack should miss when distance > AttackRange")
	}
}

func TestTryAttack_InRangeLands(t *testing.T) {
	a := NewPlayer("a", "A")
	b := NewPlayer("b", "B")
	a.X, a.Y = 0, 0
	b.X, b.Y = AttackRange-5, 0 // in range
	if !tryAttack(a, b) {
		t.Errorf("attack should land when distance < AttackRange")
	}
}

func TestTryAttack_CooldownBlocksRapidFire(t *testing.T) {
	a := NewPlayer("a", "A")
	b := NewPlayer("b", "B")
	a.X, b.X = 0, 10 // in range

	if !tryAttack(a, b) {
		t.Fatalf("first attack should land")
	}
	// Immediate second attempt — must be rejected by the cooldown.
	if tryAttack(a, b) {
		t.Errorf("second attack inside cooldown window should be rejected")
	}
}

func TestTryAttack_AfterCooldown(t *testing.T) {
	a := NewPlayer("a", "A")
	b := NewPlayer("b", "B")
	a.X, b.X = 0, 10
	if !tryAttack(a, b) {
		t.Fatal("first attack")
	}
	// Roll back the lastAttackAt past the cooldown window.
	a.lastAttackAt = time.Now().Add(-AttackCooldown * 2)
	if !tryAttack(a, b) {
		t.Errorf("attack should land again after cooldown expires")
	}
}

func TestAdvance_AttackingPlayerInRange_DealsDamage(t *testing.T) {
	m := NewMatch("m1", NewPlayer("a", "A"), NewPlayer("b", "B"))
	// Force in-range proximity.
	m.P1.X, m.P1.Y = 100, 100
	m.P2.X, m.P2.Y = 110, 100
	// Set the attack flag — Swap inside advance() will consume it.
	m.P1.attack.Store(true)
	hpBefore := m.P2.HP
	m.advance()
	if m.P2.HP >= hpBefore {
		t.Errorf("P2 HP should drop after P1 attack; before=%d after=%d", hpBefore, m.P2.HP)
	}
	if hpBefore-m.P2.HP != AttackDamage {
		t.Errorf("damage should equal AttackDamage=%d, got %d", AttackDamage, hpBefore-m.P2.HP)
	}
}

func TestAdvance_HPClampedAtZero(t *testing.T) {
	m := NewMatch("m1", NewPlayer("a", "A"), NewPlayer("b", "B"))
	m.P1.X, m.P1.Y = 0, 0
	m.P2.X, m.P2.Y = 10, 0
	m.P2.HP = 5 // less than AttackDamage so we'd overshoot zero
	m.P1.attack.Store(true)
	m.advance()
	if m.P2.HP != 0 {
		t.Errorf("HP should clamp to 0, got %d", m.P2.HP)
	}
}

func TestMatchmaker_PairsFirstAndSecond(t *testing.T) {
	mm := NewMatchmaker()
	p1 := NewPlayer("u1", "Alice")
	p2 := NewPlayer("u2", "Bob")

	// First arrival blocks until partner enqueues.
	resCh := make(chan struct{ partner *Player; initiator bool }, 1)
	go func() {
		partner, initiator, _ := mm.Enqueue(p1)
		resCh <- struct{ partner *Player; initiator bool }{partner, initiator}
	}()

	time.Sleep(20 * time.Millisecond)
	partner2, initiator2, _ := mm.Enqueue(p2)
	if partner2 != p1 {
		t.Errorf("second enqueue should pair with p1")
	}
	if !initiator2 {
		t.Errorf("second arrival should own the match (initiator=true)")
	}

	select {
	case got := <-resCh:
		if got.partner != p2 {
			t.Errorf("first enqueue should learn its partner is p2")
		}
		if got.initiator {
			t.Errorf("first arrival should not be initiator")
		}
	case <-time.After(time.Second):
		t.Fatal("first goroutine never received pair")
	}
}

func TestMatchmaker_CancelClearsSlot(t *testing.T) {
	mm := NewMatchmaker()
	p1 := NewPlayer("u1", "Alice")

	resCh := make(chan struct{ cancelled bool }, 1)
	go func() {
		_, _, cancelled := mm.Enqueue(p1)
		resCh <- struct{ cancelled bool }{cancelled}
	}()
	time.Sleep(20 * time.Millisecond)
	close(p1.Done) // simulate stream disconnect

	select {
	case got := <-resCh:
		if !got.cancelled {
			t.Error("Enqueue should report cancelled=true after Done")
		}
		if mm.waiting != nil {
			t.Error("waiting slot should be cleared after cancel")
		}
	case <-time.After(time.Second):
		t.Fatal("cancel never returned")
	}
}

func TestWinnerPrize_DefaultAndSetter(t *testing.T) {
	old := WinnerPrize()
	defer SetWinnerPrize(old)
	SetWinnerPrize(1234)
	if got := WinnerPrize(); got != 1234 {
		t.Errorf("WinnerPrize after Set = %d, want 1234", got)
	}
}
