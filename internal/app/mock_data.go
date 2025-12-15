package app

import (
	"time"

	"tergram/internal/domain"
)

// newMockData centralizes the mock chat list and messages for the mock TUI.
func newMockData() ([]domain.Chat, map[string][]domain.Message) {
	now := time.Now()

	chats := []domain.Chat{
		{ID: "1", Title: "Mom", Last: "Con ăn cơm chưa?", PeerType: "user", UnreadCount: 1},
		{ID: "2", Title: "Boss", Last: "Reminder: demo at 4PM", PeerType: "user", UnreadCount: 1},
		{ID: "3", Title: "Tech Group", Last: "Ship hôm nay nhé?", PeerType: "chat", UnreadCount: 0},
		{ID: "4", Title: "Design Team", Last: "Moodboard v3 đã xong", PeerType: "chat", UnreadCount: 3},
		{ID: "5", Title: "DevOps Alerts", Last: "[ALERT] API latency high", PeerType: "channel", UnreadCount: 5},
		{ID: "6", Title: "Reading Corner", Last: "New Bubble Tea article", PeerType: "channel", UnreadCount: 0},
	}

	messages := map[string][]domain.Message{
		"1": {
			{ID: "1", ChatID: "1", From: "Mom", Text: "Con ăn cơm chưa?", Timestamp: now.Add(-90 * time.Minute), Unread: false},
			{ID: "2", ChatID: "1", From: "Me", Text: "Chưa mẹ ơi, con đang code.", Timestamp: now.Add(-70 * time.Minute), IsMe: true},
			{ID: "3", ChatID: "1", From: "Mom", Text: "Đừng thức khuya quá nha", Timestamp: now.Add(-65 * time.Minute), Unread: true},
		},
		"2": {
			{ID: "1", ChatID: "2", From: "Boss", Text: "Update sprint board giúp anh", Timestamp: now.Add(-4 * time.Hour)},
			{ID: "2", ChatID: "2", From: "Me", Text: "Em vừa push mock UI mới", Timestamp: now.Add(-3 * time.Hour), IsMe: true},
			{ID: "3", ChatID: "2", From: "Boss", Text: "Reminder: demo at 4PM", Timestamp: now.Add(-30 * time.Minute), Unread: true},
		},
		"3": {
			{ID: "1", ChatID: "3", From: "Alice", Text: "Hello world", Timestamp: now.Add(-2 * time.Hour)},
			{ID: "2", ChatID: "3", From: "Me", Text: "Is this running in Vim?", Timestamp: now.Add(-95 * time.Minute), IsMe: true},
			{ID: "3", ChatID: "3", From: "Long", Text: "Ship hôm nay nhé?", Timestamp: now.Add(-80 * time.Minute)},
			{ID: "4", ChatID: "3", From: "System", Text: "Long pinned a message", Timestamp: now.Add(-79 * time.Minute)},
			{ID: "5", ChatID: "3", From: "Me", Text: "Ok, đang refine UI.", Timestamp: now.Add(-40 * time.Minute), IsMe: true},
		},
		"4": {
			{ID: "1", ChatID: "4", From: "Nina", Text: "Moodboard v3 đã xong", Timestamp: now.Add(-3 * time.Hour), Unread: true},
			{ID: "2", ChatID: "4", From: "Me", Text: "Để mình review", Timestamp: now.Add(-2 * time.Hour), IsMe: true},
			{ID: "3", ChatID: "4", From: "Nina", Text: "Nhớ check palette solarized nha", Timestamp: now.Add(-45 * time.Minute), Unread: true},
		},
		"5": {
			{ID: "1", ChatID: "5", From: "System", Text: "[ALERT] API latency high", Timestamp: now.Add(-15 * time.Minute), Unread: true},
			{ID: "2", ChatID: "5", From: "System", Text: "[RECOVERED] Latency back to normal", Timestamp: now.Add(-5 * time.Minute)},
			{ID: "3", ChatID: "5", From: "System", Text: "[ALERT] Error rate spiked", Timestamp: now.Add(-2 * time.Minute), Unread: true},
		},
		"6": {
			{ID: "1", ChatID: "6", From: "System", Text: "New Bubble Tea article", Timestamp: now.Add(-6 * time.Hour)},
			{ID: "2", ChatID: "6", From: "Long", Text: "Bài này nói về viewport tuning", Timestamp: now.Add(-5 * time.Hour)},
		},
	}

	return chats, messages
}
