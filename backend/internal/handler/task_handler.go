package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/Soniraja17/taskflow-soniraja/backend/internal/domain"
	"github.com/Soniraja17/taskflow-soniraja/backend/internal/middleware"
	"github.com/Soniraja17/taskflow-soniraja/backend/internal/repository"
	"github.com/Soniraja17/taskflow-soniraja/backend/internal/service"
)

type TaskHandler struct {
	tasks *service.TaskService
}

func NewTaskHandler(tasks *service.TaskService) *TaskHandler {
	return &TaskHandler{tasks: tasks}
}

func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	projectID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		Error(w, http.StatusBadRequest, "invalid project id")
		return
	}

	var req struct {
		Title       string              `json:"title"`
		Description *string             `json:"description"`
		Priority    domain.TaskPriority `json:"priority"`
		AssigneeID  *string             `json:"assignee_id"`
		DueDate     *string             `json:"due_date"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	fields := map[string]string{}
	if strings.TrimSpace(req.Title) == "" {
		fields["title"] = "is required"
	}
	if req.Priority != "" && !req.Priority.Valid() {
		fields["priority"] = "must be low, medium, or high"
	}
	if len(fields) > 0 {
		ValidationError(w, fields)
		return
	}
	if req.Priority == "" {
		req.Priority = domain.PriorityMedium
	}

	var assigneeID *uuid.UUID
	if req.AssigneeID != nil {
		id, err := uuid.Parse(*req.AssigneeID)
		if err != nil {
			ValidationError(w, map[string]string{"assignee_id": "invalid uuid"})
			return
		}
		assigneeID = &id
	}

	var dueDate *time.Time
	if req.DueDate != nil {
		d, err := time.Parse("2006-01-02", *req.DueDate)
		if err != nil {
			ValidationError(w, map[string]string{"due_date": "must be YYYY-MM-DD"})
			return
		}
		dueDate = &d
	}

	task, err := h.tasks.Create(r.Context(), projectID, userID, service.CreateTaskInput{
		Title:       strings.TrimSpace(req.Title),
		Description: req.Description,
		Priority:    req.Priority,
		AssigneeID:  assigneeID,
		DueDate:     dueDate,
	})
	if err != nil {
		mapServiceError(w, err)
		return
	}
	JSON(w, http.StatusCreated, task)
}

func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		Error(w, http.StatusBadRequest, "invalid project id")
		return
	}

	filter := repository.TaskFilter{}
	if s := r.URL.Query().Get("status"); s != "" {
		status := domain.TaskStatus(s)
		if !status.Valid() {
			ValidationError(w, map[string]string{"status": "invalid value"})
			return
		}
		filter.Status = &status
	}
	if a := r.URL.Query().Get("assignee"); a != "" {
		id, err := uuid.Parse(a)
		if err != nil {
			ValidationError(w, map[string]string{"assignee": "invalid uuid"})
			return
		}
		filter.AssigneeID = &id
	}

	tasks, err := h.tasks.ListByProject(r.Context(), projectID, filter)
	if err != nil {
		mapServiceError(w, err)
		return
	}
	JSON(w, http.StatusOK, map[string]any{"tasks": tasks})
}

func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	taskID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		Error(w, http.StatusBadRequest, "invalid task id")
		return
	}

	var req struct {
		Title       *string              `json:"title"`
		Description *string              `json:"description"`
		Status      *domain.TaskStatus   `json:"status"`
		Priority    *domain.TaskPriority `json:"priority"`
		AssigneeID  *string              `json:"assignee_id"`
		DueDate     *string              `json:"due_date"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	in := service.UpdateTaskInput{
		Title:       req.Title,
		Description: req.Description,
		Status:      req.Status,
		Priority:    req.Priority,
	}
	if req.AssigneeID != nil {
		id, err := uuid.Parse(*req.AssigneeID)
		if err != nil {
			ValidationError(w, map[string]string{"assignee_id": "invalid uuid"})
			return
		}
		in.AssigneeID = &id
	}
	if req.DueDate != nil {
		d, err := time.Parse("2006-01-02", *req.DueDate)
		if err != nil {
			ValidationError(w, map[string]string{"due_date": "must be YYYY-MM-DD"})
			return
		}
		in.DueDate = &d
	}

	task, err := h.tasks.Update(r.Context(), userID, taskID, in)
	if err != nil {
		mapServiceError(w, err)
		return
	}
	JSON(w, http.StatusOK, task)
}

func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	taskID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		Error(w, http.StatusBadRequest, "invalid task id")
		return
	}
	if err := h.tasks.Delete(r.Context(), userID, taskID); err != nil {
		mapServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
