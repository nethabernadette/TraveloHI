package domain

import "time"

// SearchEvent is the raw record of a search query. RecordSearch inserts here
// (fire-and-forget from the API path); popular + history are computed reads.
type SearchEvent struct {
	ID        string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID    string `gorm:"type:uuid;index"`     // empty for anonymous searches
	Query     string `gorm:"type:text;index;not null"`
	Kind      string `gorm:"type:text;not null"`  // "ALL" | "FLIGHT" | "HOTEL"
	CreatedAt time.Time
}

func (SearchEvent) TableName() string { return "search_events" }
