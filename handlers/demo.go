package handlers

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sort"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/kova98/barelytics.api/data"
	"github.com/kova98/barelytics.api/data/repos"
	"github.com/kova98/barelytics.api/models"
	"github.com/kova98/barelytics.api/util"

	"github.com/google/uuid"
)

const demoDomain = "barelytics.io"

var testClientID = uuid.MustParse("fa655c01-8240-4ea4-b854-ce7840fb5ace")

type DemoHandler struct {
	event  *repos.EventRepo
	goal   *repos.GoalRepo
	replay *repos.ReplayRepo
	s3     *s3.S3
}

func NewDemoHandler(event *repos.EventRepo, goal *repos.GoalRepo, replay *repos.ReplayRepo, s3 *s3.S3) *DemoHandler {
	return &DemoHandler{
		event:  event,
		goal:   goal,
		replay: replay,
		s3:     s3,
	}
}

// Demo goals based on actual barelytics.io events
var demoGoals = []models.Goal{
	{
		ID:     uuid.MustParse("a35d3236-52da-4447-b158-30a220483783"),
		Name:   "Subscribed for Updates",
		Domain: demoDomain,
		Events: []string{"landed", "coming-soon", "subscribed_for_updates"},
	},
	{
		ID:     uuid.MustParse("8b4415c1-8543-4988-ac00-b344f82d31f6"),
		Name:   "Followed Progress",
		Domain: demoDomain,
		Events: []string{"landed", "coming-soon", "clicked_follow_progress"},
	},
}

// GetStats returns real stats data for barelytics.io (same logic as EventHandler.GetStats)
func (h *DemoHandler) GetStats(w http.ResponseWriter, r *http.Request) Result {
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	if from == "" || to == "" {
		return BadRequest("Missing 'from' or 'to' query parameters")
	}

	// Use exact same logic as EventHandler.GetStats, but hardcode domain
	current, err := h.event.GetStats(from, to, demoDomain, testClientID)
	if err != nil {
		return InternalError(err, "get stats")
	}

	prevFrom, prevTo, err := util.GetPreviousDates(from, to)
	if err != nil {
		return BadRequest(err.Error())
	}

	previous, err := h.event.GetStats(prevFrom, prevTo, demoDomain, testClientID)
	if err != nil {
		return InternalError(err, "get previous stats")
	}

	stats := models.GetStatsResponse{
		Previous: previous,
		Current:  current,
	}

	return Ok(stats)
}

func (h *DemoHandler) GetDomains(w http.ResponseWriter, r *http.Request) Result {
	return Ok(map[string][]string{"domains": {demoDomain}})
}

// GetGoals returns demo goals
func (h *DemoHandler) GetGoals(w http.ResponseWriter, r *http.Request) Result {
	return Ok(models.GetGoalsResponse{
		Goals: demoGoals,
	})
}

// GetGoal returns a single demo goal
func (h *DemoHandler) GetGoal(w http.ResponseWriter, r *http.Request) Result {
	goalID := r.PathValue("goalId")

	for _, goal := range demoGoals {
		if goal.ID.String() == goalID {
			return Ok(goal)
		}
	}

	return NotFound("Goal not found")
}

// GetGoalsData returns real goals summary data (same logic as GoalHandler.GetGoalsData)
func (h *DemoHandler) GetGoalsData(w http.ResponseWriter, r *http.Request) Result {
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	if from == "" || to == "" {
		return BadRequest("Missing 'from' or 'to' query parameters")
	}

	prevFrom, prevTo, err := util.GetPreviousDates(from, to)
	if err != nil {
		return BadRequest(err.Error())
	}

	summaries := []models.GoalSummary{}

	for _, goal := range demoGoals {
		current, err := h.goal.GetGoalConversionData(goal.Events, testClientID, from, to, demoDomain)
		if err != nil {
			return InternalError(err, "get current goal conversion data")
		}

		previous, err := h.goal.GetGoalConversionData(goal.Events, testClientID, prevFrom, prevTo, demoDomain)
		if err != nil {
			return InternalError(err, "get previous goal conversion data")
		}

		change := 0.0
		if previous.Conversion > 0 {
			change = ((current.Conversion - previous.Conversion) / previous.Conversion) * 100
		} else if current.Conversion > 0 {
			change = 100.0
		}

		summaries = append(summaries, models.GoalSummary{
			Id:                 goal.ID,
			Name:               goal.Name,
			CurrentConversion:  current.Conversion,
			PreviousConversion: previous.Conversion,
			Change:             change,
		})
	}

	return Ok(models.GoalsDataResponse{
		Goals: summaries,
	})
}

// GetGoalData returns real detailed goal data (same logic as GoalHandler.GetGoalData)
func (h *DemoHandler) GetGoalData(w http.ResponseWriter, r *http.Request) Result {
	goalID := r.PathValue("goalId")

	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	if from == "" || to == "" {
		return BadRequest("Missing 'from' or 'to' query parameters")
	}

	// Find the goal
	var goal *models.Goal
	for i, g := range demoGoals {
		if g.ID.String() == goalID {
			goal = &demoGoals[i]
			break
		}
	}

	if goal == nil {
		return NotFound("Goal not found")
	}

	prevFrom, prevTo, err := util.GetPreviousDates(from, to)
	if err != nil {
		return BadRequest(err.Error())
	}

	lastEvent := goal.Events[len(goal.Events)-1]

	previous, err := h.goal.GetGoalDailyData(lastEvent, testClientID, prevFrom, prevTo, demoDomain)
	if err != nil {
		return InternalError(err, "get previous goal daily data")
	}

	current, err := h.goal.GetGoalDailyData(lastEvent, testClientID, from, to, demoDomain)
	if err != nil {
		return InternalError(err, "get goal daily data")
	}

	stepsData, err := h.goal.GetGoalConversionData(goal.Events, testClientID, from, to, demoDomain)
	if err != nil {
		return InternalError(err, "get goal steps data")
	}

	response := models.GetGoalDailyDataResponse{
		Name:     goal.Name,
		Current:  current,
		Previous: previous,
		Steps:    stepsData.Steps,
	}

	return Ok(response)
}

// GetReplays returns real session replays (same logic as ReplayHandler.GetReplays)
func (h *DemoHandler) GetReplays(w http.ResponseWriter, r *http.Request) Result {
	timestamp, err := time.Parse(time.RFC3339Nano, r.URL.Query().Get("timestamp"))
	if err != nil {
		return BadRequest("invalid timestamp")
	}

	filters, err := parseReplayFilters(r)
	if err != nil {
		return BadRequest(err.Error())
	}

	replays, err := h.replay.GetReplaysByClientID(testClientID, filters)
	if err != nil {
		return InternalError(err, "get replays")
	}

	res := groupReplays(replays)
	return Ok(paginateReplays(res, timestamp))
}

// GetReplayEndedAtEvent returns replays that ended at a specific event (same logic as ReplayHandler.GetReplayEndedAtEvent)
func (h *DemoHandler) GetReplayEndedAtEvent(w http.ResponseWriter, r *http.Request) Result {
	eventName := r.URL.Query().Get("eventName")
	if eventName == "" {
		return BadRequest("Missing 'eventName' query parameter")
	}

	timestamp, err := time.Parse(time.RFC3339Nano, r.URL.Query().Get("timestamp"))
	if err != nil {
		return BadRequest("invalid timestamp")
	}

	filters, err := parseReplayFilters(r)
	if err != nil {
		return BadRequest(err.Error())
	}

	replays, err := h.replay.GetReplayEndedAtEvent(testClientID, eventName, filters)
	if err != nil {
		return InternalError(err, "get replays ended at event")
	}

	// Use exact same grouping logic as ReplayHandler
	res := groupReplays(replays)
	return Ok(paginateReplays(res, timestamp))
}

func (h *DemoHandler) GetReplayData(w http.ResponseWriter, r *http.Request) Result {
	id := r.PathValue("id")
	sessionID, err := uuid.Parse(id)
	if err != nil {
		return BadRequest("Invalid Session ID.")
	}

	prefix := fmt.Sprintf("%s/%s/", testClientID, sessionID)
	listResult, err := h.s3.ListObjectsV2WithContext(context.Background(), &s3.ListObjectsV2Input{
		Bucket: aws.String("session-replays"),
		Prefix: aws.String(prefix),
	})
	if err != nil {
		return InternalError(err, "list session files")
	}

	if len(listResult.Contents) == 0 {
		return BadRequest("session not found")
	}

	// Sort files by key (timestamp in filename)
	sort.Slice(listResult.Contents, func(i, j int) bool {
		return *listResult.Contents[i].Key < *listResult.Contents[j].Key
	})

	// Download and concatenate all files
	var allEvents []json.RawMessage
	for _, obj := range listResult.Contents {
		result, err := h.s3.GetObjectWithContext(context.Background(), &s3.GetObjectInput{
			Bucket: aws.String("session-replays"),
			Key:    obj.Key,
		})
		if err != nil {
			slog.Error("Failed to download session file", "key", *obj.Key, "error", err)
			return InternalError(err, "download session file")
		}

		fileData, err := io.ReadAll(result.Body)
		if err != nil {
			slog.Error("Failed to read session file", "key", *obj.Key, "error", err)
			result.Body.Close()
			return InternalError(err, "read session file")
		}

		gz, err := gzip.NewReader(bytes.NewReader(fileData))
		if err != nil {
			result.Body.Close()
			return InternalError(err, "create gzip reader")
		}

		decompressedData, err := io.ReadAll(gz)
		if err != nil {
			gz.Close()
			result.Body.Close()
			return InternalError(err, "decompress session file")
		}

		var events []json.RawMessage
		if err := json.Unmarshal(decompressedData, &events); err != nil {
			slog.Error("Failed to parse session events", "key", *obj.Key, "error", err)
		} else {
			allEvents = append(allEvents, events...)
		}

		result.Body.Close()
	}

	res := struct {
		Events []json.RawMessage `json:"events"`
	}{
		Events: allEvents,
	}

	return Ok(res)
}

// groupReplays groups replay records by session and calculates duration (copied from ReplayHandler)
func groupReplays(replays []data.Replay) models.ReplayResponse {
	type sessionInfo struct {
		replay    models.Replay
		firstTime time.Time
		lastTime  time.Time
	}

	grouped := make(map[uuid.UUID]*sessionInfo)
	for _, r := range replays {
		if existing, found := grouped[r.SessionID]; !found {
			grouped[r.SessionID] = &sessionInfo{
				replay: models.Replay{
					SessionID:  r.SessionID.String(),
					DistinctID: r.DistinctID.String(),
					Timestamp:  r.Timestamp.UTC().Format(time.RFC3339Nano),
					ID:         r.ID,
					Country:    r.Country,
					Browser:    r.Browser,
					OS:         r.OS,
					Device:     r.Device,
				},
				firstTime: r.Timestamp,
				lastTime:  r.Timestamp,
			}
		} else {
			if r.Timestamp.Before(existing.firstTime) {
				existing.firstTime = r.Timestamp
				existing.replay.Timestamp = r.Timestamp.UTC().Format(time.RFC3339Nano)
				existing.replay.ID = r.ID
			}
			if r.Timestamp.After(existing.lastTime) {
				existing.lastTime = r.Timestamp
			}
		}
	}

	res := models.ReplayResponse{Replays: []models.Replay{}}
	for _, info := range grouped {
		duration := info.lastTime.Sub(info.firstTime).Milliseconds()
		info.replay.Duration = duration

		// Skip replays with duration less than 1 second
		if duration < 1000 {
			continue
		}

		res.Replays = append(res.Replays, info.replay)
	}

	// Sort replays by timestamp descending
	sort.Slice(res.Replays, func(i, j int) bool {
		left, _ := time.Parse(time.RFC3339Nano, res.Replays[i].Timestamp)
		right, _ := time.Parse(time.RFC3339Nano, res.Replays[j].Timestamp)
		return left.After(right)
	})

	return res
}
