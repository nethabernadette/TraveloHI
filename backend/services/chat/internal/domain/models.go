package domain

import "time"


type Conversation struct {
	ID            string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID        string    `gorm:"type:uuid;uniqueIndex;not null"`
	UserEmail     string    `gorm:"type:text"`               
	LastMessageAt time.Time `gorm:"type:timestamptz;not null;default:now()"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (Conversation) TableName() string { return "conversations" }

type Message struct {
	ID             string     `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	ConversationID string     `gorm:"type:uuid;index;not null"`
	SenderID       string     `gorm:"type:uuid;not null"`
	SenderRole     string     `gorm:"type:text;not null"` 
	Body           string     `gorm:"type:text;not null"`
	SeenAt         *time.Time
	CreatedAt      time.Time `gorm:"type:timestamptz;not null;default:now()"`
}

func (Message) TableName() string { return "messages" }
