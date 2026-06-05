

package hub

import (
	pb "github.com/travelohi/services/chat/internal/pb/chat"
	"sync"
)


type Subscriber struct {
	ConversationID string
	UserID         string
	Role           string
	Out            chan *pb.ServerFrame
}

const bufferSize = 32

type Hub struct {
	mu sync.RWMutex
	
	
	subs map[string]map[*Subscriber]struct{} 


	globalSubs map[*Subscriber]struct{}
}

func New() *Hub {
	return &Hub{
		subs:       map[string]map[*Subscriber]struct{}{},
		globalSubs: map[*Subscriber]struct{}{},
	}
}


func (h *Hub) Subscribe(conversationID, userID, role string) *Subscriber {
	s := &Subscriber{
		ConversationID: conversationID,
		UserID:         userID,
		Role:           role,
		Out:            make(chan *pb.ServerFrame, bufferSize),
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	set, ok := h.subs[conversationID]
	if !ok {
		set = map[*Subscriber]struct{}{}
		h.subs[conversationID] = set
	}
	set[s] = struct{}{}
	return s
}


func (h *Hub) SubscribeGlobal(userID, role string) *Subscriber {
	s := &Subscriber{
		ConversationID: "",
		UserID:         userID,
		Role:           role,
		Out:            make(chan *pb.ServerFrame, bufferSize),
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.globalSubs[s] = struct{}{}
	return s
}

func (h *Hub) Unsubscribe(s *Subscriber) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if s.ConversationID == "" {
		
		delete(h.globalSubs, s)
	} else if set, ok := h.subs[s.ConversationID]; ok {
		delete(set, s)
		if len(set) == 0 {
			delete(h.subs, s.ConversationID)
		}
	}
	close(s.Out)
}


func (h *Hub) Publish(conversationID, fromUserID string, frame *pb.ServerFrame) {
	echoSender := frame.GetMessage() != nil
	h.mu.RLock()
	defer h.mu.RUnlock()
	for sub := range h.subs[conversationID] {
		if !echoSender && sub.UserID == fromUserID {
			continue
		}
		select {
		case sub.Out <- frame:
		default:
			
		}
	}
	for sub := range h.globalSubs {
		if sub.UserID == fromUserID {
			continue
		}
		select {
		case sub.Out <- frame:
		default:
		}
	}
}
