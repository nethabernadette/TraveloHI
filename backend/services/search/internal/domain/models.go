package domain

import "time"


type SearchEvent struct {
	ID        string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID    string `gorm:"type:uuid;index"`     
	Query     string `gorm:"type:text;index;not null"`
	Kind      string `gorm:"type:text;not null"`  
	CreatedAt time.Time
}

func (SearchEvent) TableName() string { return "search_events" }
