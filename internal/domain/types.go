package domain

import (
	"strings"
	"time"
)

type SearchEvent struct {
	EventID    string
	Query      string
	OccurredAt time.Time
	Actor      Actor
	Source     string
	IsBot      bool
}

type Actor struct {
	UserIDHash    string
	SessionIDHash string
	IPHash        string
}

func (a Actor) Key() string {
	if value := strings.TrimSpace(a.UserIDHash); value != "" {
		return "user:" + value
	}
	if value := strings.TrimSpace(a.SessionIDHash); value != "" {
		return "session:" + value
	}
	if value := strings.TrimSpace(a.IPHash); value != "" {
		return "ip:" + value
	}
	return "unknown"
}

type TopItem struct {
	Query string `json:"query"`
	Count int64  `json:"count"`
}
