package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"fittrack/pkg/httpx"
	fitjwt "fittrack/pkg/jwt"
	"fittrack/services/workout-plan-service/internal/model"
	"fittrack/services/workout-plan-service/internal/service"
)

type Handler struct{ service *service.Service }

func New(service *service.Service) *Handler { return &Handler{service: service} }

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, _ := fitjwt.UserID(r.Context())
	var req model.Plan
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.UserID = userID
	res, err := h.service.Create(r.Context(), req)
	if errors.Is(err, service.ErrInvalidPlan) {
		httpx.Error(w, http.StatusBadRequest, "invalid plan")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "create plan failed")
		return
	}
	httpx.JSON(w, http.StatusCreated, res)
}
