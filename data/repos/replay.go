package repos

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/kova98/barelytics.api/data"
)

type ReplayRepo struct {
	db *sqlx.DB
}

func NewReplayRepo(db *sqlx.DB) *ReplayRepo {
	return &ReplayRepo{db}
}

func (r *ReplayRepo) CreateReplay(session data.Replay) error {
	query := `
		INSERT INTO replays (session_id, client_id, timestamp, country, browser, os, device, distinct_id)
		VALUES (:session_id, :client_id, :timestamp, :country, :browser, :os, :device, :distinct_id)`

	_, err := r.db.NamedExec(query, session)
	return err
}

type ReplayFilters struct {
	From   *time.Time
	To     *time.Time
	Domain string
	Before time.Time
}

// Select at most one page of whole sessions before loading recording chunks.
// MAX(timestamp) matches the session cursor emitted by groupReplays.
const replaySessionsSQL = `
 WITH candidate_sessions AS (
  SELECT session_id, MAX(timestamp) AS last_timestamp
  FROM replays
  WHERE client_id = $1
  GROUP BY session_id
  HAVING ($2::timestamptz IS NULL OR MIN(timestamp) >= $2)
     AND ($3::timestamptz IS NULL OR MIN(timestamp) < $3)
     AND MAX(timestamp) < $5
 ), page AS (
  SELECT s.session_id, s.last_timestamp
  FROM candidate_sessions s
  WHERE ($4 = '' OR $4 = 'all' OR EXISTS (
   SELECT 1 FROM events e
   WHERE e.client_id = $1 AND e.session_id = s.session_id AND e.domain = $4
  ))
  AND ($6 = '' OR (
   SELECT e.name FROM events e
   WHERE e.client_id = $1 AND e.session_id = s.session_id AND e.type = 'custom'
   ORDER BY e.timestamp DESC
   LIMIT 1
  ) = $6)
  ORDER BY s.last_timestamp DESC, s.session_id
  LIMIT 101
 )
 SELECT r.* FROM replays r
 JOIN page p ON p.session_id = r.session_id
 WHERE r.client_id = $1
 ORDER BY r.timestamp DESC`

func (r *ReplayRepo) GetReplaysByClientID(ctx context.Context, clientID uuid.UUID, filters ReplayFilters) ([]data.Replay, error) {
	return r.getReplayPage(ctx, clientID, "", filters)
}

func (r *ReplayRepo) GetReplayEndedAtEvent(ctx context.Context, clientID uuid.UUID, eventName string, filters ReplayFilters) ([]data.Replay, error) {
	return r.getReplayPage(ctx, clientID, eventName, filters)
}

func (r *ReplayRepo) getReplayPage(ctx context.Context, clientID uuid.UUID, eventName string, filters ReplayFilters) ([]data.Replay, error) {
	sessions := []data.Replay{}
	err := r.db.SelectContext(ctx, &sessions, replaySessionsSQL,
		clientID, filters.From, filters.To, filters.Domain, filters.Before, eventName)
	return sessions, err
}
