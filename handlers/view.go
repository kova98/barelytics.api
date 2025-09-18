package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ip2location/ip2location-go/v9"
	"github.com/kova98/barelytics.api/data"
	"github.com/kova98/barelytics.api/data/repos"
	"github.com/kova98/barelytics.api/models"
)

type ViewHandler struct {
	repo  *repos.ViewRepo
	locDb *ip2location.DB
}

func NewViewHandler(repo *repos.ViewRepo, db *ip2location.DB) *ViewHandler {
	return &ViewHandler{repo, db}
}

func (h *ViewHandler) PostView(w http.ResponseWriter, r *http.Request) Result {
	var req models.View
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return BadRequest("Invalid request.")
	}

	slog.Info("event", "event", req)

	ts, err := time.Parse(time.RFC3339, req.Timestamp)
	if err != nil {
		return BadRequest("Invalid timestamp format.")
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		slog.Warn("event: invalid user ID format", "error", err, "userID", req.UserID)
		return BadRequest("Invalid user ID format.")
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

	clientID, err := uuid.Parse(req.ClientId)
	if err != nil {
		slog.Warn("event: invalid client ID format", "error", err, "clientID", req.ClientId)
		return BadRequest("Invalid client ID format.")
	}

	view := data.View{
		ID:            uuid.New(),
		SessionID:     req.SessionID,
		URL:           req.URL,
		Referrer:      req.Referrer,
		UserAgent:     req.UserAgent,
		Timestamp:     ts,
		Target:        req.Target,
		UserID:        userID,
		Country:       locData.Country_short,
		City:          "", // TODO: Support cities
		DeviceType:    req.DeviceType,
		DeviceOS:      req.DeviceOS,
		DeviceBrowser: req.DeviceBrowser,
		Type:          req.Type,
		Name:          req.Name,
		ClientID:      clientID,
	}

	if _, err := h.repo.InsertView(view); err != nil {
		slog.Error("failed to insert view", "error", err)
		return InternalError(err, "post view")
	}

	return Ok(nil)
}

func (h *ViewHandler) GetStats(w http.ResponseWriter, r *http.Request) Result {
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	if from == "" || to == "" {
		return BadRequest("Missing 'from' or 'to' query parameters.")
	}
	domain := r.URL.Query().Get("domain")
	current, err := h.repo.GetStats(from, to, domain)
	if err != nil {
		slog.Error("failed to get view stats", "error", err, "from", from, "to", to)
		return InternalError(err, "get view stats")
	}

	toTime, err := time.Parse(time.RFC3339, to)
	fromTime, err := time.Parse(time.RFC3339, from)
	diff := toTime.Sub(fromTime)
	prevTo := toTime.Add(-diff)
	prevFrom := fromTime.Add(-diff)

	previous, err := h.repo.GetStats(prevFrom.Format(time.RFC3339), prevTo.Format(time.RFC3339), domain)
	if err != nil {
		slog.Error("failed to get previous view stats", "error", err, "from", prevFrom, "to", prevTo)
		return InternalError(err, "get previous view stats")
	}

	stats := models.GetStatsResponse{
		Previous: previous,
		Current:  current,
	}

	return Ok(stats)
}

func (h *ViewHandler) GetDomains(w http.ResponseWriter, r *http.Request) Result {
	domains, err := h.repo.GetDomains()
	if err != nil {
		slog.Error("failed to get view domains", "error", err)
		return InternalError(err, "get view domains")
	}

	return Ok(map[string][]string{"domains": domains})
}

func (h *ViewHandler) GetEventNames(w http.ResponseWriter, r *http.Request) Result {
	user := r.Context().Value("user").(data.User)

	names, err := h.repo.GetEventNames(user.ID)
	if err != nil {
		return InternalError(err, "get event names")
	}

	return Ok(models.GetEventNamesResponse{Names: names})
}
