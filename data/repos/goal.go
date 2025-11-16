package repos

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/kova98/barelytics.api/data"
	"github.com/kova98/barelytics.api/models"
	"github.com/lib/pq"
)

type GoalRepo struct {
	db *sqlx.DB
}

func NewGoalRepo(db *sqlx.DB) *GoalRepo {
	return &GoalRepo{db}
}

func (r *GoalRepo) CreateGoal(goal data.Goal) error {
	query := `
		INSERT INTO goals (id, client_id, name, domain, events)
		VALUES (:id, :client_id, :name, :domain, :events)`

	rows, err := r.db.NamedQuery(query, goal)
	if err != nil {
		return fmt.Errorf("create goal: %w", err)
	}
	defer rows.Close()

	return nil
}

func (r *GoalRepo) GetGoalsByClientID(clientID uuid.UUID, domain string) ([]data.Goal, error) {
	var goals []data.Goal
	query := "SELECT id, client_id, name, domain, events, created_at, updated_at FROM goals WHERE client_id = $1 AND ($2 = '' OR domain = $2) ORDER BY created_at DESC"
	err := r.db.Select(&goals, query, clientID, domain)
	if err != nil {
		return nil, err
	}

	return goals, nil
}

func (r *GoalRepo) UpdateGoal(goal data.Goal) error {
	query := `
		UPDATE goals
		SET name = :name, domain = :domain, events = :events, updated_at = now()
		WHERE id = :id AND client_id = :client_id`

	rows, err := r.db.NamedQuery(query, goal)
	if err != nil {
		return err
	}
	defer rows.Close()

	return nil
}

func (r *GoalRepo) DeleteGoal(goalID, clientID uuid.UUID) error {
	query := "DELETE FROM goals WHERE id = $1 AND client_id = $2"
	_, err := r.db.Exec(query, goalID, clientID)
	if err != nil {
		return err
	}

	return nil
}

func (r *GoalRepo) GetGoalByID(goalID uuid.UUID, clientID uuid.UUID) (*data.Goal, error) {
	var goal data.Goal
	query := "SELECT id, client_id, name, domain, events, created_at, updated_at FROM goals WHERE id = $1 AND client_id = $2"
	err := r.db.Get(&goal, query, goalID, clientID)
	if err != nil {
		return nil, err
	}

	return &goal, nil
}

func (r *GoalRepo) GetGoalConversionData(events []string, clientID uuid.UUID, startDate, endDate, domain string) (models.GoalData, error) {
	var totalVisitors int
	totalQuery := `
		SELECT COUNT(DISTINCT distinct_id) 
		FROM events 
		WHERE timestamp BETWEEN $1 AND $2 
		AND ($3 = '' OR split_part(split_part(url, '://', 2), '/', 1) = $3) 
		AND type = 'custom' 
		AND client_id = $4`

	err := r.db.Get(&totalVisitors, totalQuery, startDate, endDate, domain, clientID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.GoalData{}, nil
		}
		return models.GoalData{}, fmt.Errorf("get total visitors: %w", err)
	}

	type EventCount struct {
		EventName string `db:"event_name"`
		Count     int    `db:"count"`
	}

	var eventCounts []EventCount
	eventQuery := `
		SELECT name as event_name, COUNT(DISTINCT distinct_id) as count 
		FROM events 
		WHERE name = ANY($5) 
		AND type = 'custom' 
		AND timestamp BETWEEN $1 AND $2 
		AND ($3 = '' OR split_part(split_part(url, '://', 2), '/', 1) = $3) 
		AND client_id = $4 
		GROUP BY name`

	err = r.db.Select(&eventCounts, eventQuery, startDate, endDate, domain, clientID, pq.Array(events))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.GoalData{}, nil
		}
		return models.GoalData{}, fmt.Errorf("get event counts: %w", err)
	}

	eventMap := make(map[string]int)
	for _, ec := range eventCounts {
		eventMap[ec.EventName] = ec.Count
	}

	steps := make([]models.GoalStep, len(events))
	for i, eventName := range events {
		count := eventMap[eventName]
		conversion := 0.0
		if totalVisitors > 0 {
			conversion = float64(count) / float64(totalVisitors) * 100
		}

		steps[i] = models.GoalStep{
			Name:       eventName,
			Count:      count,
			Conversion: conversion,
		}
	}

	finalConversion := 0.0
	if len(steps) > 0 {
		finalConversion = steps[len(steps)-1].Conversion
	}

	return models.GoalData{
		Conversion: finalConversion,
		Steps:      steps,
	}, nil
}

func (r *GoalRepo) GetGoalDailyData(lastEvent string, clientID uuid.UUID, startDate, endDate, domain string) (models.GoalDailyData, error) {
	query := `
		WITH daily_visitors AS (
			SELECT 
				DATE(timestamp) as date,
				COUNT(DISTINCT distinct_id) as total_visitors
			FROM events 
			WHERE timestamp BETWEEN $1 AND $2 
			AND ($3 = '' OR split_part(split_part(url, '://', 2), '/', 1) = $3) 
			AND type = 'page_view' 
			AND client_id = $4
			GROUP BY DATE(timestamp)
		),
		daily_conversions AS (
			SELECT 
				DATE(timestamp) as date,
				COUNT(DISTINCT distinct_id) as converted_visitors
			FROM events 
			WHERE name = $5 
			AND type = 'custom' 
			AND timestamp BETWEEN $1 AND $2 
			AND ($3 = '' OR split_part(split_part(url, '://', 2), '/', 1) = $3) 
			AND client_id = $4 
			GROUP BY DATE(timestamp)
		)
		SELECT 
			dv.date,
			dv.total_visitors as visitors,
			COALESCE(dc.converted_visitors, 0) as converted_visitors,
			CASE 
				WHEN dv.total_visitors > 0 THEN 
					(COALESCE(dc.converted_visitors, 0)::float / dv.total_visitors * 100)
				ELSE 0
			END as conversion
		FROM daily_visitors dv
		LEFT JOIN daily_conversions dc ON dv.date = dc.date
		ORDER BY dv.date`

	var results []struct {
		Date              string  `db:"date"`
		Visitors          int     `db:"visitors"`
		ConvertedVisitors int     `db:"converted_visitors"`
		Conversion        float64 `db:"conversion"`
	}

	err := r.db.Select(&results, query, startDate, endDate, domain, clientID, lastEvent)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.GoalDailyData{}, nil
		}
		return models.GoalDailyData{}, fmt.Errorf("get daily goal data: %w", err)
	}

	days := make([]models.GoalDay, len(results))
	for i, result := range results {
		days[i] = models.GoalDay{
			Date:       result.Date,
			Conversion: result.Conversion,
			Visitors:   result.Visitors,
		}
	}

	return models.GoalDailyData{
		Days: days,
	}, nil
}
