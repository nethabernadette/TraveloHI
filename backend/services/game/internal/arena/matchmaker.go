package arena

import "sync"

// Matchmaker enforces "one active match at a time, two players per match."
//
// Three states:
//  1. idle      — no waiting player, no active match. New arrival parks.
//  2. waiting   — one player parked, no active match. New arrival pairs and
//                 starts the match (caller becomes initiator).
//  3. busy      — a match is currently running. New arrivals block in
//                 ResumeQueue until MarkMatchEnded is called.
//
// MarkMatchEnded must be called by the match-initiator after Match.Run
// returns so the next pair of arrivals can proceed.
type Matchmaker struct {
	mu       sync.Mutex
	waiting  *waitingSlot  // nil unless one player is parked
	busy     bool          // a match is currently in progress
	busyDone chan struct{} // closed when the active match ends
}

type waitingSlot struct {
	player *Player
	pair   chan *Player // matched partner is delivered here
}

func NewMatchmaker() *Matchmaker { return &Matchmaker{} }

// Enqueue blocks until the caller is paired with another player (or cancels
// via p.Done). When the room is busy (an active match exists), the caller
// waits for the match to end, then re-enters the pairing logic. The first
// post-match arrival parks; the next one pairs.
//
// Returns (partner, initiator, cancelled). initiator=true means the caller
// owns the Match struct + runs its loop and must call MarkMatchEnded
// afterwards so the next arrivals can proceed.
func (mm *Matchmaker) Enqueue(p *Player) (partner *Player, initiator bool, cancelled bool) {
	for {
		mm.mu.Lock()

		// State 3: a match is running. Wait for it to end, then re-check.
		if mm.busy {
			done := mm.busyDone
			mm.mu.Unlock()
			select {
			case <-done:
				continue // re-check from the top
			case <-p.Done:
				return nil, false, true
			}
		}

		// State 1: idle. Park ourselves.
		if mm.waiting == nil {
			slot := &waitingSlot{
				player: p,
				pair:   make(chan *Player, 1),
			}
			mm.waiting = slot
			mm.mu.Unlock()

			select {
			case other := <-slot.pair:
				// We're the parked player; the other side already flipped
				// busy=true under the lock, so we just return here.
				return other, false, false
			case <-p.Done:
				mm.mu.Lock()
				if mm.waiting == slot {
					mm.waiting = nil
				}
				mm.mu.Unlock()
				return nil, false, true
			}
		}

		// State 2: a player is parked. Pair, mark busy, and become initiator.
		w := mm.waiting
		mm.waiting = nil
		mm.busy = true
		mm.busyDone = make(chan struct{})
		mm.mu.Unlock()
		w.pair <- p
		return w.player, true, false
	}
}

// MarkMatchEnded signals that the active match has finished, releasing any
// players blocked in Enqueue waiting for the room to free up. Safe to call
// from the initiator goroutine after Match.Run returns; idempotent.
func (mm *Matchmaker) MarkMatchEnded() {
	mm.mu.Lock()
	defer mm.mu.Unlock()
	if !mm.busy {
		return
	}
	mm.busy = false
	if mm.busyDone != nil {
		close(mm.busyDone)
		mm.busyDone = nil
	}
}

// Status reports whether the room is currently busy and whether a player is
// parked, for the WAITING_FOR_OPPONENT / WAITING_FOR_ROOM frame the handler
// emits before/after Enqueue.
func (mm *Matchmaker) Status() (busy bool, hasWaiting bool) {
	mm.mu.Lock()
	defer mm.mu.Unlock()
	return mm.busy, mm.waiting != nil
}
