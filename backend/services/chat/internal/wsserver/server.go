package wsserver

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"github.com/travelohi/services/chat/internal/cache"
	"github.com/travelohi/services/chat/internal/domain"
	"github.com/travelohi/services/chat/internal/hub"
	authpb "github.com/travelohi/services/chat/internal/pb/auth"
	pb "github.com/travelohi/services/chat/internal/pb/chat"
	"github.com/travelohi/services/chat/internal/repository"
)

// Deps mirrors what the gRPC handler needs — same repos + hub + auth client.
// The WS server publishes to the same hub the gRPC handler reads from, so a
// browser user and a grpcurl admin can chat with each other in real time
// (useful for local dev verification).
type Deps struct {
	AuthClient    authpb.AuthServiceClient
	Conversations repository.ConversationRepository
	Messages      repository.MessageRepository
	Hub           *hub.Hub
	Cache         *cache.Cache
	Logger        *slog.Logger
}

type Server struct {
	deps     Deps
	upgrader websocket.Upgrader
}

// inboundRateLimit caps the number of frames a single socket can send per
// rolling second. Above the limit we close the socket — clients should
// debounce typing on their side, so hitting this is a sign of misuse.
const inboundRateLimit = 20

// writeDeadline is the per-write timeout. WebSocket writes are synchronous,
// so a stuck writer would back up the hub fan-out without one.
const writeDeadline = 5 * time.Second

func New(deps Deps) *Server {
	return &Server{
		deps: deps,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			// Dev: accept any origin. Production should pin the SPA's origin.
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
}

// Routes returns the HTTP mux this server registers. cmd/main.go mounts it on
// the configured WS_PORT alongside the gRPC listener.
func (s *Server) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/ws/chat", s.handleChat)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	return mux
}

// handleChat upgrades the HTTP request to a WebSocket and runs the per-socket
// loop. JWT is read from `?token=...` because the browser WebSocket
// constructor doesn't allow custom headers.
func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		http.Error(w, "missing token", http.StatusUnauthorized)
		return
	}

	// Authenticate against auth-service. This is the same call every gRPC
	// AuthInterceptor makes — single source of truth for "is this session
	// still valid?"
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
	role := res.GetRole()
	if role == "" {
		role = "user"
	}

	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		// Upgrader has already written a 4xx; nothing more to do.
		return
	}
	defer func() { _ = conn.Close() }()

	if err := s.runSocket(r.Context(), conn, uid, role); err != nil && !errors.Is(err, context.Canceled) {
		s.deps.Logger.Debug("ws chat closed", "uid", uid, "err", err)
	}
}

func (s *Server) runSocket(ctx context.Context, conn *websocket.Conn, uid, role string) error {
	// First frame must be hello{conversationId}. There are three modes:
	//   - user, conversationId="" → find-or-create my single conversation
	//   - admin, conversationId="<uuid>" → join that specific conversation
	//   - admin, conversationId="" → global lobby (read-only fan-out of
	//     every Publish across all conversations). Used to drive the
	//     admin's conversation-list UI in real time.
	var first ClientFrame
	if err := conn.ReadJSON(&first); err != nil {
		return err
	}
	if first.Kind != "hello" {
		s.writeError(conn, "first frame must be hello")
		return errors.New("first frame not hello")
	}

	// Admin lobby branch — subscribe globally, no per-conversation context.
	// The reader loop will ignore msg/typing/seen frames in this mode since
	// they don't carry a conversation_id we can route to.
	if role == "admin" && first.ConversationID == "" {
		sub := s.deps.Hub.SubscribeGlobal(uid, role)
		defer s.deps.Hub.Unsubscribe(sub)
		return s.runLobbySocket(ctx, conn, sub)
	}

	conv, err := s.resolveConversation(ctx, uid, role, first.ConversationID)
	if err != nil {
		s.writeError(conn, err.Error())
		return err
	}

	// Subscribe to the hub so we receive pushes from the other side.
	sub := s.deps.Hub.Subscribe(conv.ID, uid, role)
	defer s.deps.Hub.Unsubscribe(sub)

	// Writer goroutine pumps hub events to the WebSocket. We deliberately
	// don't share conn across goroutines for writes — only this goroutine
	// writes; pings are scheduled from here too.
	writeErr := make(chan error, 2)
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				writeErr <- ctx.Err()
				return
			case <-ticker.C:
				_ = conn.SetWriteDeadline(time.Now().Add(writeDeadline))
				if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
					writeErr <- err
					return
				}
			case frame, ok := <-sub.Out:
				if !ok {
					writeErr <- nil
					return
				}
				out := translateServerFrame(frame)
				if out.Kind == "" {
					continue
				}
				_ = conn.SetWriteDeadline(time.Now().Add(writeDeadline))
				if err := conn.WriteJSON(out); err != nil {
					writeErr <- err
					return
				}
			}
		}
	}()

	// Sliding-window rate limiter on the read side. Counts messages
	// received in the most recent second; close if it tops inboundRateLimit.
	var (
		windowStart = time.Now()
		windowCount = 0
	)

	// Read loop. Decoded inbound frames are dispatched by kind.
	for {
		select {
		case err := <-writeErr:
			return err
		default:
		}

		var msg ClientFrame
		if err := conn.ReadJSON(&msg); err != nil {
			return err
		}

		now := time.Now()
		if now.Sub(windowStart) >= time.Second {
			windowStart = now
			windowCount = 0
		}
		windowCount++
		if windowCount > inboundRateLimit {
			s.writeError(conn, "rate_limited")
			return errors.New("rate limited")
		}

		switch msg.Kind {
		case "msg":
			body := strings.TrimSpace(msg.Body)
			if body == "" {
				continue
			}
			if err := s.persistAndPublish(ctx, conv.ID, uid, role, body, msg.ClientMsgID); err != nil {
				s.deps.Logger.Warn("ws chat persist failed", "err", err)
				continue
			}
		case "typing":
			// Compute receiver_id from role: admin→user_id, user→"".
			rxID := ""
			if role == "admin" {
				rxID = conv.UserID
			}
			s.deps.Hub.Publish(conv.ID, uid, &pb.ServerFrame{
				Payload: &pb.ServerFrame_Typing{Typing: &pb.TypingEvent{
					ConversationId: conv.ID,
					FromUserId:     uid,
					FromRole:       role,
					IsTyping:       msg.On,
					ReceiverId:     rxID,
				}},
			})
		case "seen":
			// MarkSeen flips persistent seen_at and publishes a SeenEvent
			// so the other side flips its ✓✓ indicator.
			n, err := s.deps.Messages.MarkSeen(ctx, conv.ID, uid, time.Now())
			if err == nil && n > 0 {
				rxID := ""
				if role == "admin" {
					rxID = conv.UserID
				}
				s.deps.Hub.Publish(conv.ID, uid, &pb.ServerFrame{
					Payload: &pb.ServerFrame_Seen{Seen: &pb.SeenEvent{
						ConversationId: conv.ID,
						ByUserId:       uid,
						UpTo:           time.Now().Unix(),
						ReceiverId:     rxID,
					}},
				})
				_ = s.invalidateListCache()
			}
		case "hello":
			// Repeated hello is illegal but cheap to ignore.
		default:
			s.writeError(conn, "unknown frame kind: "+msg.Kind)
		}
	}
}

// runLobbySocket pumps hub events for an admin lobby subscription. The
// socket is read-only: any frame from the client other than ping is dropped.
// We still read so the read pump exits cleanly on disconnect.
func (s *Server) runLobbySocket(ctx context.Context, conn *websocket.Conn, sub *hub.Subscriber) error {
	writeErr := make(chan error, 2)
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				writeErr <- ctx.Err()
				return
			case <-ticker.C:
				_ = conn.SetWriteDeadline(time.Now().Add(writeDeadline))
				if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
					writeErr <- err
					return
				}
			case frame, ok := <-sub.Out:
				if !ok {
					writeErr <- nil
					return
				}
				out := translateServerFrame(frame)
				if out.Kind == "" {
					continue
				}
				_ = conn.SetWriteDeadline(time.Now().Add(writeDeadline))
				if err := conn.WriteJSON(out); err != nil {
					writeErr <- err
					return
				}
			}
		}
	}()
	for {
		select {
		case err := <-writeErr:
			return err
		default:
		}
		// Discard inbound frames in lobby mode — it's a notification feed.
		var msg ClientFrame
		if err := conn.ReadJSON(&msg); err != nil {
			return err
		}
	}
}

// persistAndPublish mirrors the gRPC handler's same-name method. Kept local
// to the wsserver package so it doesn't have to import handler/. The
// clientMsgID is echoed on the published frame so the originating client
// can reconcile its optimistic insert.
func (s *Server) persistAndPublish(ctx context.Context, convID, senderID, senderRole, body, clientMsgID string) error {
	msg := &domain.Message{
		ConversationID: convID,
		SenderID:       senderID,
		SenderRole:     senderRole,
		Body:           body,
	}
	if err := s.deps.Messages.Insert(ctx, msg); err != nil {
		return err
	}
	_ = s.deps.Conversations.Touch(ctx, convID, time.Now().UTC())
	_ = s.invalidateListCache()

	// receiver_id: admin replies target the conversation's user_id; user
	// messages don't have a single admin owner so receiver_id stays "".
	rxID := ""
	if senderRole == "admin" {
		if c, err := s.deps.Conversations.FindByID(ctx, convID); err == nil && c != nil {
			rxID = c.UserID
		}
	}
	s.deps.Hub.Publish(convID, senderID, &pb.ServerFrame{
		Payload: &pb.ServerFrame_Message{Message: &pb.Message{
			Id:             msg.ID,
			ConversationId: msg.ConversationID,
			SenderId:       msg.SenderID,
			SenderRole:     msg.SenderRole,
			Body:           msg.Body,
			CreatedAt:      msg.CreatedAt.Unix(),
			ClientMsgId:    clientMsgID,
			ReceiverId:     rxID,
		}},
	})
	return nil
}

// resolveConversation: end-users always operate on their own (find-or-create);
// admins must specify an existing conversation_id and the convo must exist.
func (s *Server) resolveConversation(ctx context.Context, uid, role, requestedID string) (*domain.Conversation, error) {
	if role == "admin" {
		if requestedID == "" {
			return nil, errors.New("admin must specify conversationId")
		}
		c, err := s.deps.Conversations.FindByID(ctx, requestedID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, errors.New("conversation not found")
			}
			return nil, err
		}
		return c, nil
	}
	c, err := s.deps.Conversations.FindOrCreateForUser(ctx, uid, "")
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Server) invalidateListCache() error {
	if s.deps.Cache == nil {
		return nil
	}
	_ = s.deps.Cache.Delete(`chat:convlist:"":1:0`)
	_ = s.deps.Cache.Delete(`chat:convlist:"":1:50`)
	return nil
}

// translateServerFrame turns the proto fan-out frame into the JSON shape the
// browser expects. Every frame carries conversation_id so the admin lobby
// subscriber can dispatch to the right list-item / window. Empty Kind means
// "drop this frame" — e.g. an unknown payload variant we don't speak.
func translateServerFrame(f *pb.ServerFrame) ServerFrame {
	if f == nil {
		return ServerFrame{}
	}
	if m := f.GetMessage(); m != nil {
		return ServerFrame{
			Kind:           "msg",
			ConversationID: m.GetConversationId(),
			ID:             m.GetId(),
			SenderUserID:   m.GetSenderId(),
			SenderRole:     m.GetSenderRole(),
			ReceiverUserID: m.GetReceiverId(),
			Body:           m.GetBody(),
			CreatedAt:      m.GetCreatedAt(),
			SeenAt:         m.GetSeenAt(),
			ClientMsgID:    m.GetClientMsgId(),
		}
	}
	if t := f.GetTyping(); t != nil {
		return ServerFrame{
			Kind:           "typing",
			ConversationID: t.GetConversationId(),
			SenderUserID:   t.GetFromUserId(),
			SenderRole:     t.GetFromRole(),
			ReceiverUserID: t.GetReceiverId(),
			On:             t.GetIsTyping(),
		}
	}
	if se := f.GetSeen(); se != nil {
		return ServerFrame{
			Kind:           "seen",
			ConversationID: se.GetConversationId(),
			SenderUserID:   se.GetByUserId(),
			ReceiverUserID: se.GetReceiverId(),
			At:             se.GetUpTo(),
		}
	}
	return ServerFrame{}
}

func (s *Server) writeError(conn *websocket.Conn, msg string) {
	_ = conn.SetWriteDeadline(time.Now().Add(writeDeadline))
	_ = conn.WriteJSON(ServerFrame{Kind: "error", Message: msg})
}

// Avoid an unused-import lint when this file is the only user of encoding/json.
var _ = json.Marshal
