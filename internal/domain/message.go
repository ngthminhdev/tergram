package domain

import "time"

type Message struct {
	ID        string
	ChatID    string
	From      string
	Text      string
	Timestamp time.Time
	IsMe      bool
	Unread    bool
}
