package domain

import "time"

// Match is the persisted record of every game. Status flips on resolution so
// we have a tamper-evident log alongside the wallet credit that paid the prize.
type Match struct {
	ID        string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Player1ID string `gorm:"type:uuid;not null;index"`
	Player2ID string `gorm:"type:uuid;not null;index"`
	Status    string `gorm:"type:text;not null;default:'IN_PROGRESS'"`
	// Pointer so the zero-value persists as NULL; uuid columns reject empty strings.
	WinnerUserID *string    `gorm:"type:uuid"`
	PrizeAmount  int64      `gorm:"not null;default:0"`
	StartedAt    time.Time  `gorm:"type:timestamptz;not null;default:now()"`
	EndedAt      *time.Time
}

func (Match) TableName() string { return "matches" }

// PlayLog is one row per "I tried to play" — used to enforce the 3-plays /
// 10-minutes rate limit. Cheaper to query than reconstructing from Match.
type PlayLog struct {
	ID        string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID    string    `gorm:"type:uuid;index;not null"`
	CreatedAt time.Time `gorm:"type:timestamptz;not null;default:now()"`
}

func (PlayLog) TableName() string { return "play_logs" }
