package model

import "time"

type SendMessage struct {
	SenderID    string    `json:"sender_id"`
	RecipientID string    `json:"recipient_id"`
	Text        string    `json:"text"`
	CreatedAt   time.Time `json:"created_at"`
}

type BlockUser struct {
	UserID      string    `json:"user_id"`
	BlockedByID string    `json:"blocked_by_id"`
	BlockedAt   time.Time `json:"blocked_at"`
}

type CensorWord struct {
	Word       string    `json:"word"`
	CensoredAt time.Time `json:"censored_at"`
}
type SetBlockedUsers map[string]bool

type SetCensoredWords map[string]bool
