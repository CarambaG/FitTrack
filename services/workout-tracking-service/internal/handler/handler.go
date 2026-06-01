package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"fittrack/pkg/httpx"
	fitjwt "fittrack/pkg/jwt"
	"fittrack/services/workout-tracking-service/internal/model"
	"fittrack/services/workout-tracking-service/internal/repository"
	"fittrack/services/workout-tracking-service/internal/service"
)

type Handler struct {
	service *service.Service
}

func New(service *service.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, _ := fitjwt.UserID(r.Context())
	var req model.CreateWorkoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	res, err := h.service.Create(r.Context(), userID, req)
	if errors.Is(err, service.ErrInvalidWorkout) {
		httpx.Error(w, http.StatusBadRequest, "invalid workout")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "create workout failed")
		return
	}
	httpx.JSON(w, http.StatusCreated, res)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, _ := fitjwt.UserID(r.Context())
	res, err := h.service.List(r.Context(), userID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "list workouts failed")
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	userID, _ := fitjwt.UserID(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid workout id")
		return
	}
	res, err := h.service.Get(r.Context(), userID, id)
	if errors.Is(err, repository.ErrWorkoutNotFound) {
		httpx.Error(w, http.StatusNotFound, "workout not found")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "get workout failed")
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}

func (h *Handler) Complete(w http.ResponseWriter, r *http.Request) {
	userID, _ := fitjwt.UserID(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid workout id")
		return
	}
	res, err := h.service.Complete(r.Context(), userID, id)
	if errors.Is(err, repository.ErrWorkoutNotFound) {
		httpx.Error(w, http.StatusNotFound, "workout not found")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "complete workout failed")
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}
