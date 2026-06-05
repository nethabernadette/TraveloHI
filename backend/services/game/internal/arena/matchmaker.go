package arena

import "sync"


type Matchmaker struct {
	mu       sync.Mutex
	waiting  *waitingSlot  
	busy     bool          
	busyDone chan struct{} 
}

type waitingSlot struct {
	player *Player
	pair   chan *Player 
}

func NewMatchmaker() *Matchmaker { return &Matchmaker{} }


func (mm *Matchmaker) Enqueue(p *Player) (partner *Player, initiator bool, cancelled bool) {
	for {
		mm.mu.Lock()

		
		if mm.busy {
			done := mm.busyDone
			mm.mu.Unlock()
			select {
			case <-done:
				continue 
			case <-p.Done:
				return nil, false, true
			}
		}

		
		if mm.waiting == nil {
			slot := &waitingSlot{
				player: p,
				pair:   make(chan *Player, 1),
			}
			mm.waiting = slot
			mm.mu.Unlock()

			select {
			case other := <-slot.pair:
				
				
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

		
		w := mm.waiting
		mm.waiting = nil
		mm.busy = true
		mm.busyDone = make(chan struct{})
		mm.mu.Unlock()
		w.pair <- p
		return w.player, true, false
	}
}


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


func (mm *Matchmaker) Status() (busy bool, hasWaiting bool) {
	mm.mu.Lock()
	defer mm.mu.Unlock()
	return mm.busy, mm.waiting != nil
}
