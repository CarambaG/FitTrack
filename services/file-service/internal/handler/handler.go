package handler

import (
	"encoding/json"
	"net/http"

	"fittrack/pkg/httpx"
	fitjwt "fittrack/pkg/jwt"
	"fittrack/services/file-service/internal/model"
	"fittrack/services/file-service/internal/service"
)

type Handler struct{ service *service.Service }

func New(service *service.Service) *Handler { return &Handler{service: service} }

func (h *Handler) RegisterMetadata(w http.ResponseWriter, r *http.Request) {
	userID, _ := fitjwt.UserID(r.Context())
	var req model.FileObject
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.UserID = userID
	res, err := h.service.RegisterMetadata(r.Context(), req)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "file metadata failed")
		return
	}
	httpx.JSON(w, http.StatusCreated, res)
}
