package data

import (
	"tergram/internal/domain"
	"time"
)

func SeedChats() []domain.Chat {
	return []domain.Chat{
		{ID: "alice", Title: "Alice", Last: "hi"},
		{ID: "bob", Title: "Bob", Last: "ok"},
		{ID: "team", Title: "Team", Last: "meeting 9am"},
		{ID: "random", Title: "Random", Last: "meme time"},
	}
}

func SeedMessages(chatID string) []domain.Message {
	now := time.Now()

	messages := map[string][]domain.Message{
		"alice": {
			{ID: "1", ChatID: "alice", From: "Alice", Text: "Hey! How are you?", Timestamp: now.Add(-10 * time.Minute), IsMe: false},
			{ID: "2", ChatID: "alice", From: "Me", Text: "I'm good, thanks! What about you?", Timestamp: now.Add(-9 * time.Minute), IsMe: true},
			{ID: "3", ChatID: "alice", From: "Alice", Text: "Pretty good! Working on a new project", Timestamp: now.Add(-8 * time.Minute), IsMe: false},
			{ID: "4", ChatID: "alice", From: "Me", Text: "Nice! What kind of project?", Timestamp: now.Add(-7 * time.Minute), IsMe: true},
			{ID: "5", ChatID: "alice", From: "Alice", Text: "A TUI chat app with vim keybindings 😊", Timestamp: now.Add(-5 * time.Minute), IsMe: false},
		},
		"bob": {
			{ID: "1", ChatID: "bob", From: "Bob", Text: "Did you see the match yesterday?", Timestamp: now.Add(-30 * time.Minute), IsMe: false},
			{ID: "2", ChatID: "bob", From: "Me", Text: "Yeah! It was amazing!", Timestamp: now.Add(-29 * time.Minute), IsMe: true},
			{ID: "3", ChatID: "bob", From: "Bob", Text: "ok", Timestamp: now.Add(-28 * time.Minute), IsMe: false},
		},
		"team": {
			{ID: "1", ChatID: "team", From: "Manager", Text: "Team meeting tomorrow at 9am", Timestamp: now.Add(-2 * time.Hour), IsMe: false},
			{ID: "2", ChatID: "team", From: "John", Text: "Got it!", Timestamp: now.Add(-1 * time.Hour), IsMe: false},
			{ID: "3", ChatID: "team", From: "Me", Text: "I'll be there", Timestamp: now.Add(-59 * time.Minute), IsMe: true},
			{ID: "4", ChatID: "team", From: "Sarah", Text: "Can we discuss the new features?", Timestamp: now.Add(-30 * time.Minute), IsMe: false},
		},
		"random": {
			{ID: "1", ChatID: "random", From: "Random User", Text: "Check this out 🤣", Timestamp: now.Add(-15 * time.Minute), IsMe: false},
			{ID: "2", ChatID: "random", From: "Me", Text: "lol that's hilarious", Timestamp: now.Add(-14 * time.Minute), IsMe: true},
			{ID: "3", ChatID: "random", From: "Random User", Text: "meme time", Timestamp: now.Add(-10 * time.Minute), IsMe: false},
		},
	}

	if msgs, ok := messages[chatID]; ok {
		return msgs
	}
	return []domain.Message{}
}
