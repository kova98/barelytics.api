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
		INSERT INTO replays (session_id, client_id, timestamp, country, browser, os, device, user_id)
		VALUES (:session_id, :client_id, :timestamp, :country, :browser, :os, :device, :user_id)`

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
