package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type Event struct {
	SessionID string `json:"session_id"`
	Type      string `json:"type"`
	URL       string `json:"url"`
	Referrer  string `json:"referrer"`
	UserAgent string `json:"user_agent"`
	Timestamp string `json:"timestamp"`
	Target    string `json:"target,omitempty"`
}

type ViewHandler struct {
}

func NewViewHandler() *ViewHandler {
	return &ViewHandler{}
}

func (h *ViewHandler) PostView(w http.ResponseWriter, r *http.Request) Result {
	var req Event
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return BadRequest("Invalid request.")
	}

	// TODO: insert
	slog.Info("received view event", "event", req)

	return Ok(req)
}
