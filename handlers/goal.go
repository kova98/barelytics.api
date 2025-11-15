package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/kova98/barelytics.api/data"
	"github.com/kova98/barelytics.api/data/repos"
	"github.com/kova98/barelytics.api/models"
	"github.com/kova98/barelytics.api/util"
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
	if req.Domain == "" {
		return BadRequest("Domain is required.")
	}
	if len(req.Events) == 0 {
		return BadRequest("At least one event is required.")
	}

	goal := data.Goal{
		ID:       uuid.New(),
		ClientID: user.ID,
		Name:     req.Name,
		Domain:   req.Domain,
		Events:   req.Events,
	}

	if err := h.repo.CreateGoal(goal); err != nil {
		return InternalError(err, "create goal: ")
	}

	return Created(goal.ID)
}

func (h *GoalHandler) GetGoals(w http.ResponseWriter, r *http.Request) Result {
	user := r.Context().Value("user").(data.User)
	domain := r.URL.Query().Get("domain")

	goals, err := h.repo.GetGoalsByClientID(user.ID, domain)
	if err != nil {
		return InternalError(err, "get goals: ")
	}

	res := &models.GetGoalsResponse{Goals: make([]models.Goal, 0)}
	for _, g := range goals {
		res.Goals = append(res.Goals, models.Goal{
			ID:       g.ID,
			ClientID: g.ClientID,
			Name:     g.Name,
			Domain:   g.Domain,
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
	if req.Domain == "" {
		return BadRequest("Domain is required.")
	}
	if len(req.Events) == 0 {
		return BadRequest("At least one event is required.")
	}

	goal := data.Goal{
		ID:       goalID,
		ClientID: user.ID,
		Name:     req.Name,
		Domain:   req.Domain,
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
		Domain:   goal.Domain,
		Events:   goal.Events,
	}

	return Ok(res)
}

func (h *GoalHandler) GetGoalsData(w http.ResponseWriter, r *http.Request) Result {
	user := r.Context().Value("user").(data.User)

	domain := r.URL.Query().Get("domain")
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	if from == "" || to == "" {
		return BadRequest("Missing 'from' or 'to' query parameters.")
	}

	prevFrom, prevTo, err := util.GetPreviousDates(from, to)
	if err != nil {
		return BadRequest(err.Error())
	}

	goals, err := h.repo.GetGoalsByClientID(user.ID, domain)
	if err != nil {
		return InternalError(err, "get goals: ")
	}

	// TODO: Should this be optimized to use fewer queries?
	res := models.GoalsDataResponse{Goals: make([]models.GoalSummary, 0)}
	for _, goal := range goals {
		current, err := h.repo.GetGoalConversionData(goal.Events, user.ID, from, to, goal.Domain)
		if err != nil {
			return InternalError(err, "get current goal conversion data: ")
		}

		previous, err := h.repo.GetGoalConversionData(goal.Events, user.ID, prevFrom, prevTo, goal.Domain)
		if err != nil {
			return InternalError(err, "get previous goal conversion data: ")
		}

		change := 0.0
		if previous.Conversion > 0 {
			change = ((current.Conversion - previous.Conversion) / previous.Conversion) * 100
		} else {
			change = current.Conversion
		}

		summary := models.GoalSummary{
			Id:                 goal.ID,
			Name:               goal.Name,
			CurrentConversion:  current.Conversion,
			PreviousConversion: previous.Conversion,
			Change:             change,
		}

		res.Goals = append(res.Goals, summary)
	}

	return Ok(res)
}

func (h *GoalHandler) GetGoalData(w http.ResponseWriter, r *http.Request) Result {
	user := r.Context().Value("user").(data.User)

	id := r.PathValue("id")
	goalID, err := uuid.Parse(id)
	if err != nil {
		return BadRequest("Invalid Goal ID.")
	}

	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	if from == "" || to == "" {
		return BadRequest("Missing 'from' or 'to' query parameters.")
	}

	prevFrom, prevTo, err := util.GetPreviousDates(from, to)
	if err != nil {
		return BadRequest(err.Error())
	}

	goal, err := h.repo.GetGoalByID(goalID, user.ID)
	if err != nil {
		return InternalError(err, "get goal: ")
	}
	if goal.ID == uuid.Nil {
		return NotFound("Goal not found.")
	}

	lastEvent := goal.Events[len(goal.Events)-1]

	previous, err := h.repo.GetGoalDailyData(lastEvent, user.ID, prevFrom, prevTo, goal.Domain)
	if err != nil {
		return InternalError(err, "get previous goal daily data: ")
	}

	current, err := h.repo.GetGoalDailyData(lastEvent, user.ID, from, to, goal.Domain)
	if err != nil {
		return InternalError(err, "get goal daily data: ")
	}

	steps, err := h.repo.GetGoalConversionData(goal.Events, user.ID, from, to, goal.Domain)
	if err != nil {
		return InternalError(err, "get goal steps data: ")
	}

	response := models.GetGoalDailyDataResponse{
		Name:     goal.Name,
		Current:  current,
		Previous: previous,
		Steps:    steps.Steps,
	}

	return Ok(response)
}
