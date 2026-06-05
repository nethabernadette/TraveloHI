package hub

import (
	"testing"
	"time"

	pb "github.com/travelohi/services/chat/internal/pb/chat"
)

func newTypingFrame() *pb.ServerFrame {
	return &pb.ServerFrame{Payload: &pb.ServerFrame_Typing{Typing: &pb.TypingEvent{}}}
}

func TestSubscribe_AddsToConversationSet(t *testing.T) {
	h := New()
	s := h.Subscribe("conv-1", "u1", "user")
	if s == nil || s.Out == nil {
		t.Fatal("Subscribe returned a degenerate subscriber")
	}
	if len(h.subs["conv-1"]) != 1 {
		t.Errorf("expected 1 subscriber on conv-1, got %d", len(h.subs["conv-1"]))
	}
}

func TestPublish_FansOutToOtherSubscribers(t *testing.T) {
	h := New()
	user := h.Subscribe("conv-1", "u1", "user")
	admin := h.Subscribe("conv-1", "admin-1", "admin")
	defer h.Unsubscribe(user)
	defer h.Unsubscribe(admin)

	// User types — admin should receive, user should NOT.
	h.Publish("conv-1", "u1", newTypingFrame())

	select {
	case got := <-admin.Out:
		if got == nil {
			t.Error("admin received nil frame")
		}
	case <-time.After(200 * time.Millisecond):
		t.Error("admin did not receive the typing event")
	}

	select {
	case f := <-user.Out:
		t.Errorf("user (originator) should not receive their own event, got %+v", f)
	case <-time.After(50 * time.Millisecond):
		// expected — no message
	}
}

func TestPublish_SkipsOtherConversations(t *testing.T) {
	h := New()
	a := h.Subscribe("conv-1", "u1", "user")
	b := h.Subscribe("conv-2", "u2", "user")
	defer h.Unsubscribe(a)
	defer h.Unsubscribe(b)

	h.Publish("conv-1", "u1", newTypingFrame())

	select {
	case f := <-b.Out:
		t.Errorf("subscriber on conv-2 received a conv-1 frame: %+v", f)
	case <-time.After(50 * time.Millisecond):
		// expected — no cross-talk
	}
}

func TestUnsubscribe_RemovesSubscriber(t *testing.T) {
	h := New()
	s := h.Subscribe("conv-1", "u1", "user")
	if len(h.subs["conv-1"]) != 1 {
		t.Fatal("setup invariant broken")
	}
	h.Unsubscribe(s)
	if _, ok := h.subs["conv-1"]; ok && len(h.subs["conv-1"]) != 0 {
		t.Errorf("expected conv-1 set cleared after unsubscribe, got %d", len(h.subs["conv-1"]))
	}
}

func TestPublish_DropsForSlowConsumer(t *testing.T) {
	h := New()
	slow := h.Subscribe("conv-1", "slow", "user")
	defer h.Unsubscribe(slow)

	// Fill the subscriber's buffer past bufferSize without anyone reading.
	for i := 0; i < bufferSize+10; i++ {
		h.Publish("conv-1", "sender", newTypingFrame())
	}
	// Publish should never block — if it did, we'd never get here.

	// At most bufferSize frames should be queued; the rest are dropped.
	count := 0
	drainLoop:
	for {
		select {
		case <-slow.Out:
			count++
		default:
			break drainLoop
		}
	}
	if count > bufferSize {
		t.Errorf("queue should be capped at bufferSize=%d, got %d", bufferSize, count)
	}
}
