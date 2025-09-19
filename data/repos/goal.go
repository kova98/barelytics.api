package repos

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/kova98/barelytics.api/data"
)

type GoalRepo struct {
	db *sqlx.DB
}

func NewGoalRepo(db *sqlx.DB) *GoalRepo {
	return &GoalRepo{db}
}

func (r *GoalRepo) CreateGoal(goal data.Goal) error {
	query := `
		INSERT INTO goals (id, client_id, name, events) 
		VALUES (:id, :client_id, :name, :events)`

	rows, err := r.db.NamedQuery(query, goal)
	if err != nil {
		return fmt.Errorf("create goal: %w", err)
	}
	defer rows.Close()

	return nil
}

func (r *GoalRepo) GetGoalsByClientID(clientID uuid.UUID) ([]data.Goal, error) {
	var goals []data.Goal
	query := "SELECT id, client_id, name, events, created_at, updated_at FROM goals WHERE client_id = $1 ORDER BY created_at DESC"
	err := r.db.Select(&goals, query, clientID)
	if err != nil {
		return nil, err
	}

	return goals, nil
}

func (r *GoalRepo) UpdateGoal(goal data.Goal) error {
	query := `
		UPDATE goals 
		SET name = :name, events = :events, updated_at = now()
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
	query := "SELECT id, client_id, name, events, created_at, updated_at FROM goals WHERE id = $1 AND client_id = $2"
	err := r.db.Get(&goal, query, goalID, clientID)
	if err != nil {
		return nil, err
	}

	return &goal, nil
}
