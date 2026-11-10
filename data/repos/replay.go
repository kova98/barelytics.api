package repos

import (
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
}

// Filter whole sessions so boundary dates do not truncate recording durations.
const replayFilterSQL = `
 AND r.session_id IN (
  SELECT session_id FROM replays
  WHERE client_id = $1
  GROUP BY session_id
  HAVING ($2::timestamptz IS NULL OR MIN(timestamp) >= $2)
     AND ($3::timestamptz IS NULL OR MIN(timestamp) < $3)
 )
 AND ($4 = '' OR $4 = 'all' OR EXISTS (
  SELECT 1 FROM events e
  WHERE e.client_id = r.client_id AND e.session_id = r.session_id AND e.domain = $4
 ))`

func (r *ReplayRepo) GetReplaysByClientID(clientID uuid.UUID, filters ReplayFilters) ([]data.Replay, error) {
	sessions := []data.Replay{}

	query := `
		SELECT r.*
		FROM replays r
		WHERE r.client_id = $1` + replayFilterSQL + `
		ORDER BY r.timestamp DESC`

	err := r.db.Select(&sessions, query, clientID, filters.From, filters.To, filters.Domain)
	return sessions, err
}

func (r *ReplayRepo) GetReplayEndedAtEvent(clientID uuid.UUID, eventName string, filters ReplayFilters) ([]data.Replay, error) {
	sessions := []data.Replay{}

	query := `
		WITH last_events AS (
			SELECT DISTINCT ON (session_id)
				session_id,
				name,
				timestamp
			FROM events
			WHERE client_id = $1
			AND type = 'custom'
			ORDER BY session_id, timestamp DESC
		)
		SELECT
			r.id,
			r.session_id,
			r.client_id,
			r.distinct_id,
			r.timestamp,
			r.country,
			r.browser,
			r.os,
			r.device
		FROM replays r
		JOIN last_events le ON r.session_id = le.session_id
		WHERE le.name = $5
		  AND r.client_id = $1` + replayFilterSQL + `
		ORDER BY r.timestamp DESC`

	err := r.db.Select(&sessions, query, clientID, filters.From, filters.To, filters.Domain, eventName)
	return sessions, err
}
