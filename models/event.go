package models

import (
	"encoding/json"

	"github.com/kova98/barelytics.api/data/models"
)

type Event struct {
	URL        string          `json:"url"`
	Referrer   string          `json:"referrer"`
	UserAgent  string          `json:"userAgent"`
	Target     string          `json:"target"`
	SessionID  string          `json:"sessionId"`
	Timestamp  string          `json:"timestamp"`
	DistinctID string          `json:"distinctId"`
	Type       string          `json:"type"`
	Name       string          `json:"name"`
	ClientId   string          `json:"clientId"`
	Events     json.RawMessage `json:"events,omitempty"`
}

type GetStatsResponse struct {
	Previous models.Stats `json:"previous"`
	Current  models.Stats `json:"current"`
}

type GetEventNamesResponse struct {
	Names []string `json:"names"`
}
