// Package hub is the in-memory pub/sub fan-out for live chat. Each connected
// stream registers a subscriber; the handler calls Publish after persisting a
// message and every subscriber on the same conversation receives a non-blocking
// push. Single-instance only; for multi-instance we'd swap this for Redis pub/sub.
package hub

import (
	pb "github.com/travelohi/services/chat/internal/pb/chat"
	"sync"
)

// Subscriber is a writer of ServerFrames bound to a specific user_id on a
// specific conversation. The hub never writes more than the bufferSize before
// dropping events for that subscriber.
type Subscriber struct {
	ConversationID string
	UserID         string
	Role           string
	Out            chan *pb.ServerFrame
}

const bufferSize = 32

type Hub struct {
	mu sync.RWMutex
	// subs is the per-conversation subscriber set. A user or admin who
	// opened a per-conversation socket lives here.
	subs map[string]map[*Subscriber]struct{} // conversation_id -> set
	// globalSubs is the admin-lobby subscriber set. An admin who opened a
	// global socket (no conversation_id) lives here and receives a copy of
	// every Publish for any conversation. The lobby is used to drive
	// real-time updates to the admin's conversation list (unread badges,
	// new conversation rows) without requiring a per-conversation socket
	// for every row.
	globalSubs map[*Subscriber]struct{}
}

func New() *Hub {
	return &Hub{
		subs:       map[string]map[*Subscriber]struct{}{},
		globalSubs: map[*Subscriber]struct{}{},
	}
}

// Subscribe registers a new subscriber and returns it (with the writer chan).
// Caller must Unsubscribe when the stream ends so we don't leak goroutines.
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

// SubscribeGlobal registers an admin lobby subscriber. The lobby receives a
// fan-out copy of every Publish across every conversation; it's the channel
// the admin's conversation-list UI consumes to surface live unread badges
// for conversations they haven't opened yet.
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
		// Global subscriber — remove from the lobby set.
		delete(h.globalSubs, s)
	} else if set, ok := h.subs[s.ConversationID]; ok {
		delete(set, s)
		if len(set) == 0 {
			delete(h.subs, s.ConversationID)
		}
	}
	close(s.Out)
}

// Publish fan-outs a frame to per-conversation subscribers, with a frame-
// kind-aware echo policy:
//
//   - Message frames echo to the sender too. This is what lets the sender's
//     own bubble materialize with the server-authoritative id + timestamp
//     once the row is persisted (the client dedupes its optimistic insert
//     via client_msg_id).
//   - Typing and Seen frames skip the sender — echoing them would just be
//     noise the client would filter out anyway.
//
// Lobby (admin global) subscribers still skip their own originated frames;
// their UI handles self-actions locally.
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
			// Slow consumer; drop the event. Production would log a metric.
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
