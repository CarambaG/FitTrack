package handler

import (
	"encoding/json"
	"net/http"

	"fittrack/pkg/httpx"
	fitjwt "fittrack/pkg/jwt"
	"fittrack/services/audit-service/internal/model"
	"fittrack/services/audit-service/internal/service"
)

type Handler struct{ service *service.Service }

func New(service *service.Service) *Handler { return &Handler{service: service} }

func (h *Handler) Save(w http.ResponseWriter, r *http.Request) {
	userID, _ := fitjwt.UserID(r.Context())
	var req model.AuditRecord
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.UserID == 0 {
		req.UserID = userID
	}
	res, err := h.service.Save(r.Context(), req)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "audit failed")
		return
	}
	httpx.JSON(w, http.StatusCreated, res)
}
