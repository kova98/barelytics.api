package handlers

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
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

func (h *ReplayHandler) CreateReplay(events json.RawMessage, meta Metadata) Result {
	if meta.DeviceType == "bot" {
		return Ok(nil)
	}

	// Compress events
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write(events); err != nil {
		return InternalError(err, "create session: gzip write")
	}
	if err := gz.Close(); err != nil {
		return InternalError(err, "create session: gzip close")
	}

	key := fmt.Sprintf("%s/%s/%s.json", meta.ClientID, meta.SessionID, time.Now().Format("20060102-150405"))
	_, err := h.s3Client.PutObjectWithContext(context.Background(), &s3.PutObjectInput{
		Bucket:      aws.String("session-replays"),
		Key:         aws.String(key),
		Body:        bytes.NewReader(buf.Bytes()),
		ContentType: aws.String("application/json"),
	})

	if err != nil {
		return InternalError(err, "create session: s3 put object")
	}

	replay := data.Replay{
		SessionID:  meta.SessionID,
		DistinctID: meta.DistinctID,
		ClientID:   meta.ClientID,
		Timestamp:  meta.Timestamp,
		Country:    meta.Country,
		Browser:    meta.DeviceBrowser,
		OS:         meta.DeviceOS,
		Device:     meta.DeviceType,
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

	res := h.groupReplays(replays)

	return Ok(res)
}

func (h *ReplayHandler) GetReplayEndedAtEvent(w http.ResponseWriter, r *http.Request) Result {
	user := r.Context().Value("user").(data.User)
	eventName := r.URL.Query().Get("eventName")
	if eventName == "" {
		return BadRequest("Missing 'eventName' query parameter.")
	}

	replays, err := h.repo.GetReplayEndedAtEvent(user.ID, eventName)
	if err != nil {
		return InternalError(err, "get replay ended at event")
	}

	res := h.groupReplays(replays)

	return Ok(res)
}

func (h *ReplayHandler) groupReplays(replays []data.Replay) models.ReplayResponse {
	// Group replays by SessionID and calculate duration
	type sessionInfo struct {
		replay    models.Replay
		firstTime time.Time
		lastTime  time.Time
	}

	grouped := make(map[uuid.UUID]*sessionInfo)
	for _, r := range replays {
		if existing, found := grouped[r.SessionID]; !found {
			// First replay for this session
			grouped[r.SessionID] = &sessionInfo{
				replay: models.Replay{
					SessionID:  r.SessionID.String(),
					DistinctID: r.DistinctID.String(),
					Timestamp:  r.Timestamp.Format(time.RFC3339),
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
			// Update first and last timestamps
			if r.Timestamp.Before(existing.firstTime) {
				existing.firstTime = r.Timestamp
				// Update the base replay info with the earliest timestamp
				existing.replay.Timestamp = r.Timestamp.Format(time.RFC3339)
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

		// Skip replays with duration less than 1 second. Unfortunately, this will include all replays that were saved
		// in a single batch.
		// TODO: Save duration info during replay creation to avoid this issue.
		if duration < 1000 {
			continue
		}

		res.Replays = append(res.Replays, info.replay)
	}

	// Sort replays by timestamp descending
	sort.Slice(res.Replays, func(i, j int) bool {
		return res.Replays[i].Timestamp > res.Replays[j].Timestamp
	})

	return res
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
					slog.Error("First event not '4'. Found '4' event later in the stream", "index", i)
					break
				}
			}
			if !found {
				slog.Error("Event '4' not found in entire stream", "event1_type")
			}

			return InternalError(errors.New("invalid session"), "Invalid session data. First event is not '4'.")
		}

		if event2.Type != 2 {
			slog.Error("Second event is not '2'", "event2_type", event2.Type)
			return InternalError(errors.New("invalid session"), "Invalid session data. Second event is not '2'.")
		}
	}

	res := struct {
		Events []json.RawMessage `json:"events"`
	}{
		Events: allEvents,
	}

	return Ok(res)
}
