package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"impact/internal/models"
	"impact/internal/service"
)

type ImpactHandler struct {
	Service *service.ImpactService
}

func NewImpactHandler(s *service.ImpactService) *ImpactHandler {
	return &ImpactHandler{Service: s}
}

func (h *ImpactHandler) CreateImpact(w http.ResponseWriter, r *http.Request) {
	var req models.ImpactRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	if req.IncidentID == "" || req.BusinessImpact < 0 || req.ServicesAffected < 0 || req.UsersAffected < 0 {
		h.respondError(w, http.StatusBadRequest, "missing or invalid fields")
		return
	}

	impact, err := h.Service.CreateImpact(r.Context(), req)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.respondJSON(w, http.StatusOK, impact)
}

func (h *ImpactHandler) GetImpact(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/impact/")
	if id == "" {
		h.respondError(w, http.StatusBadRequest, "missing id")
		return
	}

	impact, err := h.Service.GetImpact(r.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			h.respondError(w, http.StatusNotFound, "impact not found")
			return
		}
		h.respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.respondJSON(w, http.StatusOK, impact)
}

func (h *ImpactHandler) GetAllImpacts(w http.ResponseWriter, r *http.Request) {
	impacts, err := h.Service.GetAllImpacts(r.Context())
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.respondJSON(w, http.StatusOK, impacts)
}

func (h *ImpactHandler) DeleteImpact(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/impact/")
	if id == "" {
		h.respondError(w, http.StatusBadRequest, "missing id")
		return
	}

	if err := h.Service.DeleteImpact(r.Context(), id); err != nil {
		if err == sql.ErrNoRows {
			h.respondError(w, http.StatusNotFound, "impact not found")
			return
		}
		h.respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]string{"deleted": id})
}

func (h *ImpactHandler) respondJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func (h *ImpactHandler) respondError(w http.ResponseWriter, status int, message string) {
	h.respondJSON(w, status, map[string]string{"error": message})
}
