package models

import "time"

type Replay struct {
	ID        int       `db:"id" json:"id"`
	SessionID string    `db:"session_id" json:"session_id"`
	ClientID  string    `db:"client_id" json:"client_id"`
	Timestamp time.Time `db:"timestamp" json:"timestamp"`
}
