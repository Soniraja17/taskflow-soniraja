package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/Soniraja17/taskflow-soniraja/backend/internal/middleware"
	"github.com/Soniraja17/taskflow-soniraja/backend/internal/repository"
	"github.com/Soniraja17/taskflow-soniraja/backend/internal/service"
)

type ProjectHandler struct {
	projects *service.ProjectService
	tasks    repository.TaskRepository
}

func NewProjectHandler(projects *service.ProjectService, tasks repository.TaskRepository) *ProjectHandler {
	return &ProjectHandler{projects: projects, tasks: tasks}
}

func (h *ProjectHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())

	var req struct {
		Name        string  `json:"name"`
		Description *string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		ValidationError(w, map[string]string{"name": "is required"})
		return
	}

	p, err := h.projects.Create(r.Context(), userID, strings.TrimSpace(req.Name), req.Description)
	if err != nil {
		Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	JSON(w, http.StatusCreated, p)
}

func (h *ProjectHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	projects, err := h.projects.ListForUser(r.Context(), userID)
	if err != nil {
		Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	JSON(w, http.StatusOK, projects)
}

func (h *ProjectHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		Error(w, http.StatusBadRequest, "invalid project id")
		return
	}

	p, err := h.projects.GetByID(r.Context(), id)
	if err != nil {
		mapServiceError(w, err)
		return
	}

	tasks, _ := h.tasks.ListByProject(r.Context(), id, repository.TaskFilter{})
	JSON(w, http.StatusOK, map[string]any{
		"id":          p.ID,
		"name":        p.Name,
		"description": p.Description,
		"owner_id":    p.OwnerID,
		"created_at":  p.CreatedAt,
		"tasks":       tasks,
	})
}

func (h *ProjectHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		Error(w, http.StatusBadRequest, "invalid project id")
		return
	}

	var req struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	p, err := h.projects.Update(r.Context(), userID, id, req.Name, req.Description)
	if err != nil {
		mapServiceError(w, err)
		return
	}
	JSON(w, http.StatusOK, p)
}

func (h *ProjectHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		Error(w, http.StatusBadRequest, "invalid project id")
		return
	}
	if err := h.projects.Delete(r.Context(), userID, id); err != nil {
		mapServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func mapServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		Error(w, http.StatusNotFound, "not found")
	case errors.Is(err, service.ErrForbidden):
		Error(w, http.StatusForbidden, "forbidden")
	case errors.Is(err, service.ErrUnauthorized):
		Error(w, http.StatusUnauthorized, "unauthorized")
	case errors.Is(err, service.ErrConflict):
		Error(w, http.StatusConflict, "conflict")
	case errors.Is(err, service.ErrInvalidInput):
		Error(w, http.StatusBadRequest, err.Error())
	default:
		Error(w, http.StatusInternalServerError, "internal error")
	}
}
