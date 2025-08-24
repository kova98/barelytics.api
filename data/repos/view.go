package repos

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/kova98/barelytics.api/data"
)

type ViewRepo struct {
	db *sqlx.DB
}

func NewViewRepo(db *sqlx.DB) *ViewRepo {
	return &ViewRepo{db}
}

func (r *ViewRepo) InsertView(user data.View) (uuid.UUID, error) {
	query := `
		INSERT INTO views (id, session_id, url, referrer, user_agent, timestamp, target) 
		VALUES (:id, :session_id, :url, :referrer, :user_agent, :timestamp, :target)
		RETURNING id`

	rows, err := r.db.NamedQuery(query, user)
	if err != nil {
		return uuid.Nil, fmt.Errorf("insert view: %w", err)
	}
	defer rows.Close()

	var id uuid.UUID
	if rows.Next() {
		err = rows.Scan(&id)
		if err != nil {
			return uuid.Nil, fmt.Errorf("scan returned id: %w", err)
		}
	}

	return id, nil
}
