package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/kova98/barelytics.api/data"
	"github.com/kova98/barelytics.api/data/repos"
	"github.com/kova98/barelytics.api/models"
)

type GoalHandler struct {
	repo *repos.GoalRepo
}

func NewGoalHandler(repo *repos.GoalRepo) *GoalHandler {
	return &GoalHandler{repo}
}

func (h *GoalHandler) CreateGoal(w http.ResponseWriter, r *http.Request) Result {
	user := r.Context().Value("user").(data.User)

	var req models.GoalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return BadRequest("Invalid request.")
	}

	// Basic validation
	if req.Name == "" {
		return BadRequest("Goal name is required.")
	}
	if len(req.Events) == 0 {
		return BadRequest("At least one event is required.")
	}

	goal := data.Goal{
		ID:       uuid.New(),
		ClientID: user.ID,
		Name:     req.Name,
		Events:   req.Events,
	}

	if err := h.repo.CreateGoal(goal); err != nil {
		return InternalError(err, "create goal: ")
	}

	return Created(goal.ID)
}

func (h *GoalHandler) GetGoals(w http.ResponseWriter, r *http.Request) Result {
	user := r.Context().Value("user").(data.User)

	goals, err := h.repo.GetGoalsByClientID(user.ID)
	if err != nil {
		return InternalError(err, "get goals: ")
	}

	res := &models.GetGoalsResponse{Goals: make([]models.Goal, 0)}
	for _, g := range goals {
		res.Goals = append(res.Goals, models.Goal{
			ID:       g.ID,
			ClientID: g.ClientID,
			Name:     g.Name,
			Events:   g.Events,
		})
	}

	return Ok(res)
}

func (h *GoalHandler) UpdateGoal(w http.ResponseWriter, r *http.Request) Result {
	user := r.Context().Value("user").(data.User)

	goalIDStr := r.PathValue("id")
	goalID, err := uuid.Parse(goalIDStr)
	if err != nil {
		return BadRequest("Invalid goal ID.")
	}

	var req models.GoalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return BadRequest("Invalid request.")
	}

	if req.Name == "" {
		return BadRequest("Goal name is required.")
	}
	if len(req.Events) == 0 {
		return BadRequest("At least one event is required.")
	}

	goal := data.Goal{
		ID:       goalID,
		ClientID: user.ID,
		Name:     req.Name,
		Events:   req.Events,
	}

	if err := h.repo.UpdateGoal(goal); err != nil {
		return InternalError(err, "update goal: ")
	}

	return Ok(nil)
}

func (h *GoalHandler) DeleteGoal(w http.ResponseWriter, r *http.Request) Result {
	user := r.Context().Value("user").(data.User)

	id := r.PathValue("id")
	goalID, err := uuid.Parse(id)
	if err != nil {
		return BadRequest("Invalid Goal ID.")
	}

	err = h.repo.DeleteGoal(goalID, user.ID)
	if err != nil {
		return InternalError(err, "delete goal: ")
	}

	return Ok(nil)
}

func (h *GoalHandler) GetGoal(w http.ResponseWriter, r *http.Request) Result {
	user := r.Context().Value("user").(data.User)

	id := r.PathValue("id")
	goalID, err := uuid.Parse(id)
	if err != nil {
		return BadRequest("Invalid Goal ID.")
	}

	goal, err := h.repo.GetGoalByID(goalID, user.ID)
	if err != nil {
		return InternalError(err, "get goal: ")
	}
	if goal.ID == uuid.Nil {
		return NotFound("Goal not found.")
	}

	res := models.Goal{
		ID:       goal.ID,
		ClientID: goal.ClientID,
		Name:     goal.Name,
		Events:   goal.Events,
	}

	return Ok(res)
}
