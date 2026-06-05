package domain

import "time"


type Match struct {
	ID        string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Player1ID string `gorm:"type:uuid;not null;index"`
	Player2ID string `gorm:"type:uuid;not null;index"`
	Status    string `gorm:"type:text;not null;default:'IN_PROGRESS'"`
	
	WinnerUserID *string    `gorm:"type:uuid"`
	PrizeAmount  int64      `gorm:"not null;default:0"`
	StartedAt    time.Time  `gorm:"type:timestamptz;not null;default:now()"`
	EndedAt      *time.Time
}

func (Match) TableName() string { return "matches" }


type PlayLog struct {
	ID        string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID    string    `gorm:"type:uuid;index;not null"`
	CreatedAt time.Time `gorm:"type:timestamptz;not null;default:now()"`
}

func (PlayLog) TableName() string { return "play_logs" }
