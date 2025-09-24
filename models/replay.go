package models

type ReplayResponse struct {
	Replays []Replay `json:"replays"`
}

type Replay struct {
	SessionID string `json:"sessionId"`
	UserID    string `json:"userId"`
	Timestamp string `json:"timestamp"`
	ID        int    `json:"id"`
	Country   string `json:"country"`
	Browser   string `json:"browser"`
	OS        string `json:"os"`
	Device    string `json:"device"`
	Duration  int64  `json:"duration,omitempty"`
}
