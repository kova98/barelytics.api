package models

import (
	"github.com/google/uuid"
)

type Goal struct {
	ID       uuid.UUID `json:"id"`
	ClientID uuid.UUID `json:"clientId" `
	Name     string    `json:"name"`
	Domain   string    `json:"domain"`
	Events   []string  `json:"events"`
}

type GoalRequest struct {
	Name   string   `json:"name"`
	Domain string   `json:"domain"`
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

type GoalsDataResponse struct {
	Goals []GoalSummary `json:"goals"`
}

type GoalSummary struct {
	Id                 uuid.UUID `json:"id"`
	Name               string    `json:"name"`
	CurrentConversion  float64   `json:"currentConversion"`
	PreviousConversion float64   `json:"previousConversion"`
	Change             float64   `json:"change"`
}

type GoalDay struct {
	Date       string  `json:"date" db:"date"`
	Conversion float64 `json:"conversion"`
	Visitors   int     `json:"visitors"`
}

type GoalDailyData struct {
	Days []GoalDay `json:"days"`
}

type GetGoalDailyDataResponse struct {
	Name     string        `json:"name"`
	Current  GoalDailyData `json:"current"`
	Previous GoalDailyData `json:"previous"`
	Steps    []GoalStep    `json:"steps"`
}
