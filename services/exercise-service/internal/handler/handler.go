package handler

import (
	"net/http"

	"fittrack/pkg/httpx"
	"fittrack/services/exercise-service/internal/model"
	"fittrack/services/exercise-service/internal/service"
)

type Handler struct {
	service *service.Service
}

func New(service *service.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.List(r.Context(), model.Filter{
		MuscleGroup: r.URL.Query().Get("muscle_group"),
		Equipment:   r.URL.Query().Get("equipment"),
		Difficulty:  r.URL.Query().Get("difficulty"),
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "exercise list failed")
		return
	}
	httpx.JSON(w, http.StatusOK, items)
}
