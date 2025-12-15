package domain

type Chat struct {
	ID          string
	Title       string
	Last        string
	PeerType    string // "user", "chat", "channel"
	UnreadCount int
}
