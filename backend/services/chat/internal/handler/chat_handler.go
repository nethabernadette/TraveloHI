package handler

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/travelohi/backend/services/chat/internal/cache"
	"github.com/travelohi/backend/services/chat/internal/domain"
	"github.com/travelohi/backend/services/chat/internal/hub"
	"github.com/travelohi/backend/services/chat/internal/interceptor"
	commonpb "github.com/travelohi/backend/services/chat/internal/pb/common"
	pb "github.com/travelohi/backend/services/chat/internal/pb/chat"
	userpb "github.com/travelohi/backend/services/chat/internal/pb/user"
	"github.com/travelohi/backend/services/chat/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const convListCacheTTL = 30 * time.Second

type ChatHandler struct {
	pb.UnimplementedChatServiceServer
	convs  repository.ConversationRepository
	msgs   repository.MessageRepository
	hub    *hub.Hub
	cache  *cache.Cache
	users  userpb.UserServiceClient
	logger *slog.Logger
}

func NewChatHandler(convs repository.ConversationRepository, msgs repository.MessageRepository, h *hub.Hub, c *cache.Cache, users userpb.UserServiceClient, logger *slog.Logger) *ChatHandler {
	return &ChatHandler{convs: convs, msgs: msgs, hub: h, cache: c, users: users, logger: logger}
}

func convListCacheKey(search string, page, pageSize int32) string {
	return fmt.Sprintf("chat:convlist:%q:%d:%d", search, page, pageSize)
}

func (h *ChatHandler) invalidateListCache() {
	_ = h.cache.Delete(convListCacheKey("", 1, 0))
	_ = h.cache.Delete(convListCacheKey("", 1, 50))
}

func (h *ChatHandler) Ping(ctx context.Context, _ *commonpb.Empty) (*pb.PingResponse, error) {
	return &pb.PingResponse{Message: "pong from chat-service"}, nil
}

func (h *ChatHandler) Connect(stream pb.ChatService_ConnectServer) error {
	ctx := stream.Context()
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return status.Error(codes.Unauthenticated, "missing user context")
	}
	role, _ := interceptor.RoleFrom(ctx)
	if role == "" {
		role = "user"
	}

	first, err := stream.Recv()
	if err != nil {
		return err
	}
	init := first.GetInit()
	if init == nil {
		return status.Error(codes.InvalidArgument, "first frame must be ConnectInit")
	}

	conv, err := h.resolveConversation(ctx, uid, role, init.GetConversationId())
	if err != nil {
		return err
	}

	sub := h.hub.Subscribe(conv.ID, uid, role)
	defer h.hub.Unsubscribe(sub)

	writerErr := make(chan error, 1)
	go func() {
		for frame := range sub.Out {
			if err := stream.Send(frame); err != nil {
				writerErr <- err
				return
			}
		}
		writerErr <- nil
	}()

	for {
		select {
		case err := <-writerErr:
			return err
		default:
		}

		frame, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}

		switch p := frame.GetPayload().(type) {
		case *pb.ClientFrame_Send:
			body := p.Send.GetBody()
			if body == "" {
				continue
			}
			if _, err := h.persistAndPublish(ctx, conv.ID, uid, role, body, ""); err != nil {
				h.logger.Warn("message insert failed", "err", err)
				continue
			}
		case *pb.ClientFrame_Typing:
			h.hub.Publish(conv.ID, uid, &pb.ServerFrame{
				Payload: &pb.ServerFrame_Typing{Typing: &pb.TypingEvent{
					ConversationId: conv.ID,
					FromUserId:     uid,
					FromRole:       role,
					IsTyping:       p.Typing.GetIsTyping(),
					ReceiverId:     typingReceiverIDFor(role, conv.UserID),
				}},
			})
		case *pb.ClientFrame_Init:
		}
	}
}


func (h *ChatHandler) ListConversations(ctx context.Context, req *pb.ListConversationsRequest) (*pb.ListConversationsResponse, error) {
	role, _ := interceptor.RoleFrom(ctx)
	if role != "admin" {
		return nil, status.Error(codes.PermissionDenied, "admin role required")
	}
	page := req.GetPage()
	pageSize := req.GetPageSize()
	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = 50
	}
	search := req.GetSearch()
	if search == "" {
		search = req.GetEmailContains()
	}

	rows, total, err := h.convs.List(ctx, "", int(page), int(pageSize))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	idents := h.lookupIdentities(ctx, rows)

	out := &pb.ListConversationsResponse{Page: page, PageSize: pageSize}
	for i := range rows {
		c := &rows[i]
		fu, fa, _ := h.msgs.UnreadCounts(ctx, c.ID)
		preview := h.lastMessagePreview(ctx, c.ID)
		ident := idents[c.UserID]

		if search != "" && !identMatchesSearch(c, ident, search) {
			continue
		}

		conv := &pb.Conversation{
			Id:                 c.ID,
			UserId:             c.UserID,
			UserEmail:          c.UserEmail,
			LastMessageAt:      c.LastMessageAt.Unix(),
			UnreadForUser:      int32(fu),
			UnreadForAdmin:     int32(fa),
			LastMessagePreview: preview,
		}
		if ident != nil {
			if ident.GetEmail() != "" {
				conv.UserEmail = ident.GetEmail()
			}
			conv.UserFirstName = ident.GetFirstName()
			conv.UserLastName = ident.GetLastName()
			conv.UserAvatarUrl = buildAvatarDataURL(ident.GetAvatarData(), ident.GetAvatarContentType())
		}
		out.Conversations = append(out.Conversations, conv)
	}
	out.Total = int32(len(out.Conversations))
	if search == "" {
		out.Total = int32(total)
	}
	return out, nil
}

func (h *ChatHandler) lookupIdentities(ctx context.Context, rows []domain.Conversation) map[string]*userpb.UserInfo {
	if h.users == nil || len(rows) == 0 {
		return nil
	}
	ids := make([]string, 0, len(rows))
	for i := range rows {
		ids = append(ids, rows[i].UserID)
	}

	res, err := h.users.LookupUsers(interceptor.Forward(ctx), &userpb.LookupUsersRequest{UserIds: ids})
	if err != nil {
		h.logger.Warn("user.LookupUsers failed; falling back to email-only display", "err", err)
		return nil
	}
	out := make(map[string]*userpb.UserInfo, len(res.GetUsers()))
	for _, u := range res.GetUsers() {
		out[u.GetUserId()] = u
	}
	return out
}

func (h *ChatHandler) lastMessagePreview(ctx context.Context, convID string) string {
	rows, _, err := h.msgs.List(ctx, convID, 1, 1)
	if err != nil || len(rows) == 0 {
		return ""
	}
	_, total, _ := h.msgs.List(ctx, convID, 1, 1) 
	_ = total
	all, _, err := h.msgs.List(ctx, convID, 1, 200)
	if err != nil || len(all) == 0 {
		return ""
	}
	body := all[len(all)-1].Body
	if len(body) > 80 {
		body = body[:80] + "…"
	}
	return body
}

func identMatchesSearch(c *domain.Conversation, ident *userpb.UserInfo, search string) bool {
	if search == "" {
		return true
	}
	needle := lowercase(search)
	if matches(c.UserEmail, needle) {
		return true
	}
	if ident == nil {
		return false
	}
	if matches(ident.GetEmail(), needle) {
		return true
	}
	if matches(ident.GetFirstName(), needle) {
		return true
	}
	if matches(ident.GetLastName(), needle) {
		return true
	}
	full := ident.GetFirstName() + " " + ident.GetLastName()
	return matches(full, needle)
}

func matches(haystack, needle string) bool {
	if haystack == "" {
		return false
	}
	return contains(lowercase(haystack), needle)
}

func buildAvatarDataURL(data []byte, contentType string) string {
	if len(data) == 0 || contentType == "" {
		return ""
	}
	return "data:" + contentType + ";base64," + base64.StdEncoding.EncodeToString(data)
}

func lowercase(s string) string {
	out := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		out[i] = c
	}
	return string(out)
}

func contains(haystack, needle string) bool {
	if len(needle) == 0 {
		return true
	}
	if len(needle) > len(haystack) {
		return false
	}
	for i := 0; i+len(needle) <= len(haystack); i++ {
		match := true
		for j := 0; j < len(needle); j++ {
			if haystack[i+j] != needle[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

func (h *ChatHandler) GetMessages(ctx context.Context, req *pb.GetMessagesRequest) (*pb.GetMessagesResponse, error) {
	uid, _ := interceptor.UserIDFrom(ctx)
	role, _ := interceptor.RoleFrom(ctx)
	conv, err := h.resolveConversation(ctx, uid, role, req.GetConversationId())
	if err != nil {
		return nil, err
	}
	page := int(req.GetPage())
	pageSize := int(req.GetPageSize())
	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = 50
	}
	rows, total, err := h.msgs.List(ctx, conv.ID, page, pageSize)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := &pb.GetMessagesResponse{Page: int32(page), PageSize: int32(pageSize), Total: int32(total)}
	for i := range rows {
		out.Messages = append(out.Messages, messageToProto(&rows[i]))
	}
	return out, nil
}

func (h *ChatHandler) MarkSeen(ctx context.Context, req *pb.MarkSeenRequest) (*commonpb.Empty, error) {
	uid, _ := interceptor.UserIDFrom(ctx)
	role, _ := interceptor.RoleFrom(ctx)
	conv, err := h.resolveConversation(ctx, uid, role, req.GetConversationId())
	if err != nil {
		return nil, err
	}
	var upTo time.Time
	if t := req.GetUpTo(); t > 0 {
		upTo = time.Unix(t, 0).UTC()
	}
	n, err := h.msgs.MarkSeen(ctx, conv.ID, uid, upTo)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if n > 0 {
		
		h.invalidateListCache()
		
		upTo := req.GetUpTo()
		if upTo == 0 {
			upTo = time.Now().Unix()
		}
		h.hub.Publish(conv.ID, uid, &pb.ServerFrame{
			Payload: &pb.ServerFrame_Seen{Seen: &pb.SeenEvent{
				ConversationId: conv.ID,
				ByUserId:       uid,
				UpTo:           upTo,
				ReceiverId:     seenReceiverIDFor(role, conv.UserID),
			}},
		})
	}
	return &commonpb.Empty{}, nil
}

func (h *ChatHandler) SendMessage(ctx context.Context, req *pb.SendMessageRequest) (*pb.Message, error) {
	uid, ok := interceptor.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user context")
	}
	role, _ := interceptor.RoleFrom(ctx)
	if role == "" {
		role = "user"
	}
	body := req.GetBody()
	if body == "" {
		return nil, status.Error(codes.InvalidArgument, "body must not be empty")
	}
	conv, err := h.resolveConversation(ctx, uid, role, req.GetConversationId())
	if err != nil {
		return nil, err
	}
	msg, err := h.persistAndPublish(ctx, conv.ID, uid, role, body, req.GetClientMsgId())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := messageToProto(msg)
	out.ClientMsgId = req.GetClientMsgId()
	return out, nil
}

func (h *ChatHandler) persistAndPublish(ctx context.Context, convID, senderID, senderRole, body, clientMsgID string) (*domain.Message, error) {
	msg := &domain.Message{
		ConversationID: convID,
		SenderID:       senderID,
		SenderRole:     senderRole,
		Body:           body,
	}
	if err := h.msgs.Insert(ctx, msg); err != nil {
		return nil, err
	}
	_ = h.convs.Touch(ctx, convID, time.Now().UTC())
	h.invalidateListCache()
	out := messageToProto(msg)
	out.ClientMsgId = clientMsgID 
	out.ReceiverId = h.receiverIDFor(ctx, convID, senderRole)
	h.hub.Publish(convID, senderID, &pb.ServerFrame{
		Payload: &pb.ServerFrame_Message{Message: out},
	})
	return msg, nil
}

func (h *ChatHandler) receiverIDFor(ctx context.Context, convID, senderRole string) string {
	if senderRole != "admin" {
		return ""
	}
	c, err := h.convs.FindByID(ctx, convID)
	if err != nil || c == nil {
		return ""
	}
	return c.UserID
}


func (h *ChatHandler) resolveConversation(ctx context.Context, uid, role, requestedID string) (*domain.Conversation, error) {
	if role == "admin" {
		if requestedID == "" {
			return nil, status.Error(codes.InvalidArgument, "admin must specify conversation_id")
		}
		c, err := h.convs.FindByID(ctx, requestedID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, status.Error(codes.NotFound, "conversation not found")
			}
			return nil, status.Error(codes.Internal, err.Error())
		}
		return c, nil
	}
	c, err := h.convs.FindOrCreateForUser(ctx, uid, "")
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return c, nil
}

func typingReceiverIDFor(senderRole, convUserID string) string {
	if senderRole == "admin" {
		return convUserID
	}
	return ""
}

func seenReceiverIDFor(viewerRole, convUserID string) string {
	if viewerRole == "admin" {
		return convUserID
	}
	return ""
}

func messageToProto(m *domain.Message) *pb.Message {
	seen := int64(0)
	if m.SeenAt != nil {
		seen = m.SeenAt.Unix()
	}
	return &pb.Message{
		Id:             m.ID,
		ConversationId: m.ConversationID,
		SenderId:       m.SenderID,
		SenderRole:     m.SenderRole,
		Body:           m.Body,
		CreatedAt:      m.CreatedAt.Unix(),
		SeenAt:         seen,
	}
}
