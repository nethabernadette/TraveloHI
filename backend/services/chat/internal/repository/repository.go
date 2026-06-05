package repository

import (
	"context"
	"errors"
	"time"

	"github.com/travelohi/services/chat/internal/domain"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("not found")

type ConversationRepository interface {
	FindOrCreateForUser(ctx context.Context, userID, email string) (*domain.Conversation, error)
	FindByID(ctx context.Context, id string) (*domain.Conversation, error)
	List(ctx context.Context, emailContains string, page, pageSize int) ([]domain.Conversation, int64, error)
	Touch(ctx context.Context, id string, ts time.Time) error
}

type MessageRepository interface {
	Insert(ctx context.Context, m *domain.Message) error
	List(ctx context.Context, conversationID string, page, pageSize int) ([]domain.Message, int64, error)
	MarkSeen(ctx context.Context, conversationID, byUserID string, upTo time.Time) (int64, error)
	UnreadCounts(ctx context.Context, conversationID string) (forUser, forAdmin int, err error)
}

type conversationRepository struct{ db *gorm.DB }
type messageRepository struct{ db *gorm.DB }

func NewConversationRepository(db *gorm.DB) ConversationRepository {
	return &conversationRepository{db: db}
}
func NewMessageRepository(db *gorm.DB) MessageRepository { return &messageRepository{db: db} }

func (r *conversationRepository) FindOrCreateForUser(ctx context.Context, userID, email string) (*domain.Conversation, error) {
	var c domain.Conversation
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&c).Error
	if err == nil {
		// Refresh denormalized email if it changed.
		if email != "" && c.UserEmail != email {
			_ = r.db.WithContext(ctx).Model(&c).Update("user_email", email).Error
			c.UserEmail = email
		}
		return &c, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	c = domain.Conversation{UserID: userID, UserEmail: email, LastMessageAt: time.Now().UTC()}
	if err := r.db.WithContext(ctx).Create(&c).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *conversationRepository) FindByID(ctx context.Context, id string) (*domain.Conversation, error) {
	var c domain.Conversation
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&c).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &c, nil
}

func (r *conversationRepository) List(ctx context.Context, emailContains string, page, pageSize int) ([]domain.Conversation, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}
	tx := r.db.WithContext(ctx).Model(&domain.Conversation{})
	if emailContains != "" {
		tx = tx.Where("user_email ILIKE ?", "%"+emailContains+"%")
	}
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var out []domain.Conversation
	err := tx.Order("last_message_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&out).Error
	return out, total, err
}

func (r *conversationRepository) Touch(ctx context.Context, id string, ts time.Time) error {
	return r.db.WithContext(ctx).Model(&domain.Conversation{}).Where("id = ?", id).Update("last_message_at", ts).Error
}

func (r *messageRepository) Insert(ctx context.Context, m *domain.Message) error {
	return r.db.WithContext(ctx).Create(m).Error
}

func (r *messageRepository) List(ctx context.Context, conversationID string, page, pageSize int) ([]domain.Message, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}
	var total int64
	if err := r.db.WithContext(ctx).Model(&domain.Message{}).Where("conversation_id = ?", conversationID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var out []domain.Message
	// ASC so the client receives messages oldest-first — the natural
	// top-to-bottom chat-window ordering. Previously DESC, which made the
	// browser show the most recent message at the TOP of the list and any
	// live-pushed messages at the bottom (reversed). Fixed for #82.
	err := r.db.WithContext(ctx).
		Where("conversation_id = ?", conversationID).
		Order("created_at ASC, id ASC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&out).Error
	return out, total, err
}

// MarkSeen flips seen_at on every unseen message in the conversation that
// wasn't sent by `byUserID` and was created_at <= upTo. Returns rows affected.
func (r *messageRepository) MarkSeen(ctx context.Context, conversationID, byUserID string, upTo time.Time) (int64, error) {
	now := time.Now().UTC()
	tx := r.db.WithContext(ctx).Model(&domain.Message{}).
		Where("conversation_id = ? AND sender_id <> ? AND seen_at IS NULL", conversationID, byUserID)
	if !upTo.IsZero() {
		tx = tx.Where("created_at <= ?", upTo)
	}
	res := tx.Update("seen_at", now)
	return res.RowsAffected, res.Error
}

func (r *messageRepository) UnreadCounts(ctx context.Context, conversationID string) (int, int, error) {
	var forUser, forAdmin int64
	if err := r.db.WithContext(ctx).Model(&domain.Message{}).
		Where("conversation_id = ? AND sender_role = 'admin' AND seen_at IS NULL", conversationID).
		Count(&forUser).Error; err != nil {
		return 0, 0, err
	}
	if err := r.db.WithContext(ctx).Model(&domain.Message{}).
		Where("conversation_id = ? AND sender_role = 'user' AND seen_at IS NULL", conversationID).
		Count(&forAdmin).Error; err != nil {
		return 0, 0, err
	}
	return int(forUser), int(forAdmin), nil
}
