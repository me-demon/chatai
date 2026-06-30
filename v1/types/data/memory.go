package data

import "time"

type Chat struct {
	Date     time.Time
	UserID   string
	ChatID   string
	ShortMsg string
}

type ChatMessage struct {
	Date          time.Time
	ChatID        string
	ChatMessageID string
	ReqMessage    string
	AnsMessage    string
}
