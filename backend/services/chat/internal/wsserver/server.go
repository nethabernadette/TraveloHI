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
	"github.com/travelohi/backend/services/chat/internal/cache"
	"github.com/travelohi/backend/services/chat/internal/domain"
	"github.com/travelohi/backend/services/chat/internal/hub"
	authpb "github.com/travelohi/backend/services/chat/internal/pb/auth"
	pb "github.com/travelohi/backend/services/chat/internal/pb/chat"
	"github.com/travelohi/backend/services/chat/internal/repository"
)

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

const inboundRateLimit = 20

const writeDeadline = 5 * time.Second

func New(deps Deps) *Server {
	return &Server{
		deps: deps,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
}

func (s *Server) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/ws/chat", s.handleChat)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	return mux
}

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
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
	role := res.GetRole()
	if role == "" {
		role = "user"
	}

	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer func() { _ = conn.Close() }()

	if err := s.runSocket(r.Context(), conn, uid, role); err != nil && !errors.Is(err, context.Canceled) {
		s.deps.Logger.Debug("ws chat closed", "uid", uid, "err", err)
	}
}

func (s *Server) runSocket(ctx context.Context, conn *websocket.Conn, uid, role string) error {

	var first ClientFrame
	if err := conn.ReadJSON(&first); err != nil {
		return err
	}
	if first.Kind != "hello" {
		s.writeError(conn, "first frame must be hello")
		return errors.New("first frame not hello")
	}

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

	sub := s.deps.Hub.Subscribe(conv.ID, uid, role)
	defer s.deps.Hub.Unsubscribe(sub)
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

	var (
		windowStart = time.Now()
		windowCount = 0
	)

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
			
		default:
			s.writeError(conn, "unknown frame kind: "+msg.Kind)
		}
	}
}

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
		var msg ClientFrame
		if err := conn.ReadJSON(&msg); err != nil {
			return err
		}
	}
}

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

var _ = json.Marshal
