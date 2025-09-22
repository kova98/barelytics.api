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
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/google/uuid"
	"github.com/kova98/barelytics.api/config"
	"github.com/kova98/barelytics.api/data"
	"github.com/kova98/barelytics.api/data/models"
	"github.com/kova98/barelytics.api/data/repos"
	appModels "github.com/kova98/barelytics.api/models"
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
	var req appModels.ReplayRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return BadRequest("Invalid request.")
	}

	// Compress the events data
	var buf bytes.Buffer
	gzWriter := gzip.NewWriter(&buf)
	if _, err := gzWriter.Write(req.Events); err != nil {
		return InternalError(err, "create session: gzip write")
	}
	gzWriter.Close()

	// File path: sessions/{client_id}/{session_id}/{timestamp}.json.gz
	key := fmt.Sprintf("%s/%s/%s.json.gz", req.ClientID, req.SessionID, time.Now().Format("20060102-150405"))

	_, err := h.s3Client.PutObjectWithContext(context.Background(), &s3.PutObjectInput{
		Bucket:          aws.String("session-replays"),
		Key:             aws.String(key),
		Body:            bytes.NewReader(buf.Bytes()),
		ContentType:     aws.String("application/gzip"),
		ContentEncoding: aws.String("gzip"),
	})

	if err != nil {
		return InternalError(err, "create session: s3 put object")
	}

	replay := &models.Replay{
		SessionID: req.SessionID,
		ClientID:  req.ClientID,
	}

	if err := h.repo.CreateReplay(replay); err != nil {
		return InternalError(err, "create session: db insert")
	}

	return Ok(nil)
}

func (h *ReplayHandler) GetSessions(w http.ResponseWriter, r *http.Request) Result {
	user := r.Context().Value("user").(data.User)

	sessions, err := h.repo.GetReplaysByClientID(user.ID)
	if err != nil {
		return InternalError(err, "get sessions")
	}

	return Ok(sessions)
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
			continue
		}

		gzReader, err := gzip.NewReader(result.Body)
		if err != nil {
			slog.Error("Failed to decompress session file", "key", *obj.Key, "error", err)
			result.Body.Close()
			continue
		}

		data, err := io.ReadAll(gzReader)
		if err != nil {
			slog.Error("Failed to read session file", "key", *obj.Key, "error", err)
			gzReader.Close()
			result.Body.Close()
			continue
		}

		var events []json.RawMessage
		if err := json.Unmarshal(data, &events); err != nil {
			slog.Error("Failed to parse session events", "key", *obj.Key, "error", err)
		} else {
			allEvents = append(allEvents, events...)
		}

		gzReader.Close()
		result.Body.Close()
	}

	res := struct {
		Events []json.RawMessage `json:"events"`
	}{
		Events: allEvents,
	}

	return Ok(res)
}
