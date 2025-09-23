package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sort"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/google/uuid"
	"github.com/kova98/barelytics.api/config"
	"github.com/kova98/barelytics.api/data"
	"github.com/kova98/barelytics.api/data/repos"
	"github.com/kova98/barelytics.api/models"
)

type ReplayHandler struct {
	s3Client *s3.S3
	repo     *repos.ReplayRepo
}

func NewReplayHandler(repo *repos.ReplayRepo) *ReplayHandler {
	sess, err := session.NewSession(&aws.Config{
		Region:           aws.String("eu-central-1"),
		Endpoint:         aws.String(config.Config.StorageURL),
		S3ForcePathStyle: aws.Bool(true),
		Credentials:      credentials.NewStaticCredentials(config.Config.StorageID, config.Config.StorageSecret, ""),
	})
	if err != nil {
		slog.Error("Failed to create S3 session", "error", err)
		return nil
	}

	return &ReplayHandler{
		s3Client: s3.New(sess),
		repo:     repo,
	}
}

func (h *ReplayHandler) CreateReplay(w http.ResponseWriter, r *http.Request) Result {
	var req models.ReplayRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return BadRequest("Invalid request.")
	}

	key := fmt.Sprintf("%s/%s/%s.json", req.ClientID, req.SessionID, time.Now().Format("20060102-150405"))

	_, err := h.s3Client.PutObjectWithContext(context.Background(), &s3.PutObjectInput{
		Bucket:      aws.String("session-replays"),
		Key:         aws.String(key),
		Body:        bytes.NewReader(req.Events),
		ContentType: aws.String("application/json"),
	})

	if err != nil {
		return InternalError(err, "create session: s3 put object")
	}

	ts, err := time.Parse(time.RFC3339, req.Timestamp)
	if err != nil {
		return BadRequest("Invalid timestamp format.")
	}

	replay := data.Replay{
		SessionID: req.SessionID,
		ClientID:  req.ClientID,
		Timestamp: ts,
	}

	if err := h.repo.CreateReplay(replay); err != nil {
		return InternalError(err, "create session: db insert")
	}

	return Ok(nil)
}

func (h *ReplayHandler) GetReplays(w http.ResponseWriter, r *http.Request) Result {
	user := r.Context().Value("user").(data.User)

	replays, err := h.repo.GetReplaysByClientID(user.ID)
	if err != nil {
		return InternalError(err, "get replays")
	}

	// Group replays by SessionID and get the earliest timestamp for each session
	grouped := make(map[string]data.Replay)
	for _, r := range replays {
		if existing, found := grouped[r.SessionID]; !found || r.Timestamp.Before(existing.Timestamp) {
			grouped[r.SessionID] = r
		}
	}

	res := models.ReplayResponse{Replays: []models.Replay{}}
	for _, r := range grouped {
		res.Replays = append(res.Replays, models.Replay{
			SessionID: r.SessionID,
			Timestamp: r.Timestamp.Format(time.RFC3339),
			ID:        r.ID,
		})
	}

	return Ok(res)
}

func (h *ReplayHandler) GetReplayData(w http.ResponseWriter, r *http.Request) Result {
	user := r.Context().Value("user").(data.User)

	id := r.PathValue("id")
	sessionID, err := uuid.Parse(id)
	if err != nil {
		return BadRequest("Invalid Session ID.")
	}

	prefix := fmt.Sprintf("%s/%s/", user.ID, sessionID)
	listResult, err := h.s3Client.ListObjectsV2WithContext(context.Background(), &s3.ListObjectsV2Input{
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
		result, err := h.s3Client.GetObjectWithContext(context.Background(), &s3.GetObjectInput{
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

		var events []json.RawMessage
		if err := json.Unmarshal(fileData, &events); err != nil {
			slog.Error("Failed to parse session events", "key", *obj.Key, "error", err)
		} else {
			allEvents = append(allEvents, events...)
		}

		result.Body.Close()
	}

	type event struct {
		Type int `json:"type"`
	}

	// Deserialize event 1 and 2 to check their types
	if len(allEvents) >= 2 {
		var event1, event2 event
		if err := json.Unmarshal(allEvents[0], &event1); err != nil {
			slog.Error("Failed to parse first event", "error", err)
		}
		if err := json.Unmarshal(allEvents[1], &event2); err != nil {
			slog.Error("Failed to parse second event", "error", err)
		}

		if event1.Type != 4 {
			slog.Warn("First event is not '4'", "event1_type", event1.Type)

			// go through all events and check if there's any '4' event
			found := false
			for i, e := range allEvents {
				var ev event
				if err := json.Unmarshal(e, &ev); err != nil {
					slog.Error("Failed to parse event while searching for '4'", "index", i, "error", err)
					continue
				}
				if ev.Type == 4 {
					found = true
					slog.Info("Found '4' event later in the stream", "index", i)
					break
				}
			}
			if !found {
				slog.Warn("No '4' event found in the entire event stream")
			}
		}

		if event2.Type != 2 {
			slog.Warn("Second event is not '2'", "event2_type", event2.Type)
		}
	}

	res := struct {
		Events []json.RawMessage `json:"events"`
	}{
		Events: allEvents,
	}

	return Ok(res)
}
