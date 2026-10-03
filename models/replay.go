package models

type ReplayResponse struct {
	Replays    []Replay `json:"items"`
	NextCursor *string  `json:"nextCursor"`
}

type Replay struct {
	SessionID  string `json:"sessionId"`
	DistinctID string `json:"distinctId"`
	Timestamp  string `json:"timestamp"`
	ID         int    `json:"id"`
	Country    string `json:"country"`
	Browser    string `json:"browser"`
	OS         string `json:"os"`
	Device     string `json:"device"`
	Duration   int64  `json:"duration"`
}
