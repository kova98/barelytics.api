package models

import (
	"encoding/json"

	"github.com/kova98/barelytics.api/data/models"
)

// TODO: switch to camelCase
type Event struct {
	URL       string          `json:"url"`
	Referrer  string          `json:"referrer"`
	UserAgent string          `json:"user_agent"`
	Target    string          `json:"target"`
	SessionID string          `json:"session_id"`
	Timestamp string          `json:"timestamp"`
	UserID    string          `json:"user_id"`
	Type      string          `json:"type"`
	Name      string          `json:"name"`
	ClientId  string          `json:"clientId"`
	Events    json.RawMessage `json:"events,omitempty"`
}

type GetStatsResponse struct {
	Previous models.Stats `json:"previous"`
	Current  models.Stats `json:"current"`
}

type GetEventNamesResponse struct {
	Names []string `json:"names"`
}
