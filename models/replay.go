package models

import "encoding/json"

type ReplayRequest struct {
	SessionID string          `json:"session_id"`
	ClientID  string          `json:"client_id"`
	Events    json.RawMessage `json:"events"`
	Timestamp string          `json:"timestamp"`
}
