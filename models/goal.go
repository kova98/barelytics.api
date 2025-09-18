package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type Goal struct {
	ID        uuid.UUID      `json:"id" db:"id"`
	ClientID  uuid.UUID      `json:"client_id" db:"client_id"`
	Name      string         `json:"name" db:"name"`
	Events    pq.StringArray `json:"events" db:"events"`
	CreatedAt time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt time.Time      `json:"updated_at" db:"updated_at"`
}

type GoalRequest struct {
	Name   string   `json:"name"`
	Events []string `json:"events"`
}
