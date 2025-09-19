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

type GoalStep struct {
	Name       string  `json:"name"`
	Count      int     `json:"count"`
	Conversion float64 `json:"conversion"`
}

type GoalData struct {
	Conversion float64    `json:"conversion"`
	Steps      []GoalStep `json:"steps"`
}

type GetGoalDataResponse struct {
	Name     string   `json:"name"`
	Previous GoalData `json:"previous"`
	Current  GoalData `json:"current"`
}
