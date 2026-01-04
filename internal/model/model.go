package model

import "time"

type MessageSent struct {
	SenderID    string
	RecipientID string
	Text        string
	CreatedAt   time.Time
}

type UserBlocked struct {
	UserID      string
	BlockedByID string
	BlockedAt   time.Time
}

type UserUnblocked struct {
	UserID      string
	UnblockedBy string
	UnblockedAt time.Time
}

type WordCensored struct {
	Word       string
	CensoredAt time.Time
}

type WordUncensored struct {
	Word         string
	UncensoredAt time.Time
}
