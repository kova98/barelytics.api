package models

import "encoding/json"

type ReplayRequest struct {
	SessionID string          `json:"sessionId"`
	ClientID  string          `json:"clientId"`
	Events    json.RawMessage `json:"events"`
	Timestamp string          `json:"timestamp"`
}

type ReplayResponse struct {
	Replays []Replay `json:"replays"`
}

type Replay struct {
	SessionID string `json:"sessionId"`
	Timestamp string `json:"timestamp"`
	ID        int    `json:"id"`
}
