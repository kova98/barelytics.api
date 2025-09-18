package models

import (
	"github.com/google/uuid"
)

type Goal struct {
	ID       uuid.UUID `json:"id"`
	ClientID uuid.UUID `json:"clientId" `
	Name     string    `json:"name"`
	Events   []string  `json:"events"`
}

type GoalRequest struct {
	Name   string   `json:"name"`
	Events []string `json:"events"`
}

type GetGoalsResponse struct {
	Goals []Goal `json:"goals"`
}
