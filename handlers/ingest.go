package handlers

import (
	"compress/gzip"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ip2location/ip2location-go/v9"
	"github.com/kova98/barelytics.api/models"
	"github.com/medama-io/go-useragent"
)

type IngestHandler struct {
	locDb         *ip2location.DB
	EventHandler  *EventHandler
	ReplayHandler *ReplayHandler
}

func NewIngestHandler(locDb *ip2location.DB, eventHandler *EventHandler, replayHandler *ReplayHandler) *IngestHandler {
	return &IngestHandler{
		locDb:         locDb,
		EventHandler:  eventHandler,
		ReplayHandler: replayHandler,
	}
}

type Metadata struct {
	City          string
	Country       string
	DeviceType    string
	DeviceOS      string
	DeviceBrowser string
	ClientID      uuid.UUID
	DistinctID    uuid.UUID
	Timestamp     time.Time
	SessionID     uuid.UUID
}

func (h *IngestHandler) Ingest(w http.ResponseWriter, r *http.Request) Result {
	// Limit compressed size to 5 MB
	r.Body = http.MaxBytesReader(w, r.Body, 5<<20)
	defer r.Body.Close()

	var reader io.Reader = r.Body

	gz, err := gzip.NewReader(r.Body)
	if err != nil {
		return BadRequest("Invalid gzip data.")
	}
	defer gz.Close()

	// Limit decompressed size to 5 MB
	reader = io.LimitReader(gz, 5<<20)

	var req models.Event
	if err := json.NewDecoder(reader).Decode(&req); err != nil {
		return BadRequest("Invalid request.")
	}

	ts, err := time.Parse(time.RFC3339, req.Timestamp)
	if err != nil {
		return BadRequest("Invalid timestamp format.")
	}

	distinctID, err := uuid.Parse(req.DistinctID)
	if err != nil {
		slog.Warn("event: invalid user ID format", "error", err, "distinctID", req.DistinctID)
		return BadRequest("Invalid user ID format.")
	}

	clientID, err := uuid.Parse(req.ClientId)
	if err != nil {
		slog.Warn("event: invalid client ID format", "error", err, "clientID", req.ClientId)
		return BadRequest("Invalid client ID format.")
	}

	sessionID, err := uuid.Parse(req.SessionID)
	if err != nil {
		slog.Warn("event: invalid session ID format", "error", err, "sessionID", req.SessionID)
		return BadRequest("Invalid session ID format.")
	}

	ip := r.RemoteAddr
	forwardedFor := r.Header.Get("X-Forwarded-For")
	if forwardedFor != "" {
		splits := strings.Split(forwardedFor, ",")
		ip = strings.TrimSpace(splits[0])
	}

	locData, err := h.locDb.Get_all(ip)
	if err != nil {
		slog.Error("failed to get location data", "error", err, "ip", ip)
	}

	deviceData, err := parseUserAgent(req.UserAgent)
	if err != nil {
		slog.Warn("event: failed to parse user agent", "error", err, "userAgent", req.UserAgent)
	}

	if deviceData.Type == "" {
		slog.Warn("ingest: empty device type", "userAgent", req.UserAgent, "ip", ip, "type", req.Type)
	}
	if deviceData.OS == "" {
		slog.Warn("ingest: empty device OS", "userAgent", req.UserAgent, "ip", ip, "type", req.Type)
	}
	if deviceData.Browser == "" {
		slog.Warn("ingest: empty device browser", "userAgent", req.UserAgent, "ip", ip, "type", req.Type)
	}

	meta := Metadata{
		City:          locData.City,
		Country:       locData.Country_short,
		DeviceType:    deviceData.Type,
		DeviceOS:      deviceData.OS,
		DeviceBrowser: deviceData.Browser,
		ClientID:      clientID,
		DistinctID:    distinctID,
		Timestamp:     ts,
		SessionID:     sessionID,
	}

	switch req.Type {
	case "page_view":
		return h.EventHandler.PostEvent(meta, req)
	case "custom":
		return h.EventHandler.PostEvent(meta, req)
	case "replay":
		return h.ReplayHandler.CreateReplay(req.Events, meta)
	default:
		return BadRequest("Unknown event type: " + req.Type)
	}
}

type DeviceData struct {
	Type    string
	OS      string
	Browser string
}

func parseUserAgent(agent string) (DeviceData, error) {
	ua := useragent.NewParser()
	ag := ua.Parse(agent)

	return DeviceData{
		Type:    strings.ToLower(ag.Device().String()),
		OS:      strings.ToLower(ag.OS().String()),
		Browser: strings.ToLower(ag.Browser().String()),
	}, nil
}
