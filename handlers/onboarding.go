package handlers

import (
	"net/http"

	"github.com/kova98/barelytics.api/data"
	"github.com/kova98/barelytics.api/data/repos"
)

type OnboardingHandler struct {
	repo *repos.EventRepo
}

func (h OnboardingHandler) CheckEventOnboarding(w http.ResponseWriter, r *http.Request) Result {
	user := r.Context().Value("user").(data.User)

	onboarded, err := h.repo.AnyEventExists(user.ID)
	if err != nil {
		return InternalError(err, "check event onboarding")
	}

	return Ok(map[string]bool{"onboarded": onboarded})
}

func NewOnboardingHandler(repo *repos.EventRepo) *OnboardingHandler {
	return &OnboardingHandler{
		repo: repo,
	}
}
