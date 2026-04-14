package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/Soniraja17/taskflow-soniraja/backend/internal/domain"
	"github.com/Soniraja17/taskflow-soniraja/backend/internal/repository"
)

type TaskService struct {
	tasks    repository.TaskRepository
	projects repository.ProjectRepository
}

func NewTaskService(tasks repository.TaskRepository, projects repository.ProjectRepository) *TaskService {
	return &TaskService{tasks: tasks, projects: projects}
}

type CreateTaskInput struct {
	Title       string
	Description *string
	Priority    domain.TaskPriority
	AssigneeID  *uuid.UUID
	DueDate     *time.Time
}

func (s *TaskService) Create(ctx context.Context, projectID, userID uuid.UUID, in CreateTaskInput) (*domain.Task, error) {
	p, err := s.projects.GetByID(ctx, projectID)
	if err != nil || p == nil {
		return nil, ErrNotFound
	}
	now := time.Now().UTC()
	t := &domain.Task{
		ID:          uuid.New(),
		Title:       in.Title,
		Description: in.Description,
		Status:      domain.StatusTodo,
		Priority:    in.Priority,
		ProjectID:   projectID,
		AssigneeID:  in.AssigneeID,
		DueDate:     in.DueDate,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.tasks.Create(ctx, t); err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}
	return t, nil
}

func (s *TaskService) ListByProject(ctx context.Context, projectID uuid.UUID, f repository.TaskFilter) ([]domain.Task, error) {
	p, err := s.projects.GetByID(ctx, projectID)
	if err != nil || p == nil {
		return nil, ErrNotFound
	}
	return s.tasks.ListByProject(ctx, projectID, f)
}

type UpdateTaskInput struct {
	Title       *string
	Description *string
	Status      *domain.TaskStatus
	Priority    *domain.TaskPriority
	AssigneeID  *uuid.UUID
	DueDate     *time.Time
}

func (s *TaskService) Update(ctx context.Context, userID, taskID uuid.UUID, in UpdateTaskInput) (*domain.Task, error) {
	t, err := s.tasks.GetByID(ctx, taskID)
	if err != nil || t == nil {
		return nil, ErrNotFound
	}
	p, err := s.projects.GetByID(ctx, t.ProjectID)
	if err != nil || p == nil {
		return nil, ErrNotFound
	}

	if in.Title != nil {
		t.Title = *in.Title
	}
	if in.Description != nil {
		t.Description = in.Description
	}
	if in.Status != nil {
		if !in.Status.Valid() {
			return nil, fmt.Errorf("invalid status: %w", ErrInvalidInput)
		}
		t.Status = *in.Status
	}
	if in.Priority != nil {
		if !in.Priority.Valid() {
			return nil, fmt.Errorf("invalid priority: %w", ErrInvalidInput)
		}
		t.Priority = *in.Priority
	}
	if in.AssigneeID != nil {
		t.AssigneeID = in.AssigneeID
	}
	if in.DueDate != nil {
		t.DueDate = in.DueDate
	}
	t.UpdatedAt = time.Now().UTC()

	if err := s.tasks.Update(ctx, t); err != nil {
		return nil, fmt.Errorf("update task: %w", err)
	}
	return t, nil
}

func (s *TaskService) Delete(ctx context.Context, userID, taskID uuid.UUID) error {
	t, err := s.tasks.GetByID(ctx, taskID)
	if err != nil || t == nil {
		return ErrNotFound
	}
	p, err := s.projects.GetByID(ctx, t.ProjectID)
	if err != nil || p == nil {
		return ErrNotFound
	}
	if p.OwnerID != userID {
		return ErrForbidden
	}
	return s.tasks.Delete(ctx, taskID)
}
