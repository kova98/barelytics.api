package models

type View struct {
	URL       string `json:"url"`
	Referrer  string `json:"referrer"`
	UserAgent string `json:"user_agent"`
	Target    string `json:"target,omitempty"`
	SessionID string `json:"session_id"`
	Timestamp string `json:"timestamp"`
}
