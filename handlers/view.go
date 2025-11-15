package handlers

import (
	"log/slog"
	"net/http"

	"github.com/google/uuid"
	"github.com/ip2location/ip2location-go/v9"
	"github.com/kova98/barelytics.api/data"
	"github.com/kova98/barelytics.api/data/repos"
	"github.com/kova98/barelytics.api/models"
	"github.com/kova98/barelytics.api/util"
)

type ViewHandler struct {
	repo  *repos.ViewRepo
	locDb *ip2location.DB
}

func NewViewHandler(repo *repos.ViewRepo, db *ip2location.DB) *ViewHandler {
	return &ViewHandler{repo, db}
}

func (h *ViewHandler) PostView(meta Metadata, event models.Event) Result {
	view := data.View{
		ID:            uuid.New(),
		Timestamp:     meta.Timestamp,
		UserID:        meta.UserID,
		DeviceType:    meta.DeviceType,
		DeviceOS:      meta.DeviceOS,
		DeviceBrowser: meta.DeviceBrowser,
		ClientID:      meta.ClientID,
		Country:       meta.Country,
		City:          "", // TODO: Support cities
		SessionID:     meta.SessionID.String(),
		URL:           event.URL,
		Referrer:      event.Referrer,
		UserAgent:     event.UserAgent,
		Target:        event.Target,
		Type:          event.Type,
		Name:          event.Name,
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

	prevFrom, prevTo, err := util.GetPreviousDates(from, to)
	if err != nil {
		return BadRequest(err.Error())
	}

	previous, err := h.repo.GetStats(prevFrom, prevTo, domain)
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
	domain := r.URL.Query().Get("domain")

	names, err := h.repo.GetEventNames(user.ID, domain)
	if err != nil {
		return InternalError(err, "get event names")
	}

	return Ok(models.GetEventNamesResponse{Names: names})
}
