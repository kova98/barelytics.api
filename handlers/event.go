package handlers

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/ip2location/ip2location-go/v9"
	"github.com/kova98/barelytics.api/data"
	"github.com/kova98/barelytics.api/data/repos"
	"github.com/kova98/barelytics.api/models"
	"github.com/kova98/barelytics.api/util"
)

type EventHandler struct {
	repo  *repos.EventRepo
	locDb *ip2location.DB
}

func NewEventHandler(repo *repos.EventRepo, db *ip2location.DB) *EventHandler {
	return &EventHandler{repo, db}
}

func (h *EventHandler) PostEvent(meta Metadata, event models.Event) Result {
	e := data.Event{
		ID:            uuid.New(),
		Timestamp:     meta.Timestamp,
		DistinctID:    meta.DistinctID,
		DeviceType:    meta.DeviceType,
		DeviceOS:      meta.DeviceOS,
		DeviceBrowser: meta.DeviceBrowser,
		ClientID:      meta.ClientID,
		Country:       meta.Country,
		City:          "", // TODO: Support cities
		SessionID:     meta.SessionID.String(),
		URL:           event.URL,
		Domain:        extractDomain(event.URL),
		Referrer:      event.Referrer,
		UserAgent:     event.UserAgent,
		Target:        event.Target,
		Type:          event.Type,
		Name:          event.Name,
	}

	if _, err := h.repo.InsertEvent(e); err != nil {
		slog.Error("failed to insert view", "error", err)
		return InternalError(err, "post view")
	}

	return Ok(nil)
}

// extractDomain extracts the domain from a URL
// Example: "https://example.com/path" -> "example.com"
func extractDomain(url string) string {
	if url == "" {
		return ""
	}

	// Remove protocol (http:// or https://)
	parts := strings.Split(url, "://")
	if len(parts) < 2 {
		return ""
	}

	// Get the part after protocol and split by /
	domainAndPath := parts[1]
	domainParts := strings.Split(domainAndPath, "/")

	return domainParts[0]
}

func (h *EventHandler) GetStats(w http.ResponseWriter, r *http.Request) Result {
	user := r.Context().Value("user").(data.User)
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	if from == "" || to == "" {
		return BadRequest("Missing 'from' or 'to' query parameters.")
	}
	domain := r.URL.Query().Get("domain")
	current, err := h.repo.GetStats(from, to, domain, user.ID)
	if err != nil {
		slog.Error("failed to get view stats", "error", err, "from", from, "to", to)
		return InternalError(err, "get view stats")
	}

	prevFrom, prevTo, err := util.GetPreviousDates(from, to)
	if err != nil {
		return BadRequest(err.Error())
	}

	previous, err := h.repo.GetStats(prevFrom, prevTo, domain, user.ID)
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

func (h *EventHandler) GetDomains(w http.ResponseWriter, r *http.Request) Result {
	user := r.Context().Value("user").(data.User)
	domains, err := h.repo.GetDomains(user.ID)
	if err != nil {
		slog.Error("failed to get view domains", "error", err)
		return InternalError(err, "get view domains")
	}

	return Ok(map[string][]string{"domains": domains})
}

func (h *EventHandler) GetEventNames(w http.ResponseWriter, r *http.Request) Result {
	user := r.Context().Value("user").(data.User)
	domain := r.URL.Query().Get("domain")

	names, err := h.repo.GetEventNames(user.ID, domain)
	if err != nil {
		return InternalError(err, "get event names")
	}

	return Ok(models.GetEventNamesResponse{Names: names})
}
