package workout

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"fittrack-api/internal/auth"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserIDFromContext(r.Context())
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "user is not authorized")
		return
	}

	var req CreateWorkoutRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	createdWorkout, err := h.service.Create(r.Context(), userID, req)
	if err != nil {
		if errors.Is(err, ErrInvalidWorkoutInput) {
			writeJSONError(w, http.StatusBadRequest, err.Error())
			return
		}

		writeJSONError(w, http.StatusInternalServerError, "failed to create workout")
		return
	}

	writeJSON(w, http.StatusCreated, createdWorkout)
}

func (h *Handler) FindAllByUser(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserIDFromContext(r.Context())
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "user is not authorized")
		return
	}

	workouts, err := h.service.FindAllByUserID(r.Context(), userID)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to get workouts")
		return
	}

	writeJSON(w, http.StatusOK, workouts)
}

func (h *Handler) FindByID(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserIDFromContext(r.Context())
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "user is not authorized")
		return
	}

	workoutID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid workout id")
		return
	}

	foundWorkout, err := h.service.FindByID(r.Context(), userID, workoutID)
	if err != nil {
		if errors.Is(err, ErrWorkoutNotFound) {
			writeJSONError(w, http.StatusNotFound, "workout not found")
			return
		}

		writeJSONError(w, http.StatusInternalServerError, "failed to get workout")
		return
	}

	writeJSON(w, http.StatusOK, foundWorkout)
}

func writeJSON(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(data)
}

func writeJSONError(w http.ResponseWriter, statusCode int, message string) {
	writeJSON(w, statusCode, map[string]string{
		"error": message,
	})
}
