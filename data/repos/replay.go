package repos

import (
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

func (r *ReplayRepo) GetReplaysByClientID(clientID uuid.UUID) ([]data.Replay, error) {
	sessions := []data.Replay{}
	query := `
		SELECT *
		FROM replays 
		WHERE client_id = $1 
		AND device != 'bot'
		ORDER BY timestamp DESC`

	err := r.db.Select(&sessions, query, clientID)
	return sessions, err
}

func (r *ReplayRepo) GetReplayEndedAtEvent(clientID uuid.UUID, eventName string) ([]data.Replay, error) {
	query := `
		WITH last_events AS (
			SELECT DISTINCT ON (session_id)
				session_id,
				name,
				timestamp
			FROM events
			WHERE client_id = $1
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
		JOIN last_events le ON r.session_id::text = le.session_id
		WHERE le.name = $2
		AND r.device != 'bot'
		ORDER BY r.timestamp DESC`

	var replays []data.Replay
	err := r.db.Select(&replays, query, clientID, eventName)
	if err != nil {
		return nil, err
	}

	return replays, nil
}
