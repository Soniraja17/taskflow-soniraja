package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/Soniraja17/taskflow-soniraja/backend/internal/domain"
)

type TaskFilter struct {
	Status     *domain.TaskStatus
	AssigneeID *uuid.UUID
}

type TaskRepository interface {
	Create(ctx context.Context, t *domain.Task) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Task, error)
	ListByProject(ctx context.Context, projectID uuid.UUID, f TaskFilter) ([]domain.Task, error)
	Update(ctx context.Context, t *domain.Task) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type taskRepo struct{ db *sqlx.DB }

func NewTaskRepository(db *sqlx.DB) TaskRepository {
	return &taskRepo{db: db}
}

func (r *taskRepo) Create(ctx context.Context, t *domain.Task) error {
	_, err := r.db.NamedExecContext(ctx, `
		INSERT INTO tasks (id, title, description, status, priority, project_id, assignee_id, due_date, created_at, updated_at)
		VALUES (:id, :title, :description, :status, :priority, :project_id, :assignee_id, :due_date, :created_at, :updated_at)
	`, t)
	return err
}

func (r *taskRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	var t domain.Task
	err := r.db.GetContext(ctx, &t, `SELECT * FROM tasks WHERE id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get task: %w", err)
	}
	return &t, nil
}

func (r *taskRepo) ListByProject(ctx context.Context, projectID uuid.UUID, f TaskFilter) ([]domain.Task, error) {
	query := `SELECT * FROM tasks WHERE project_id = $1`
	args := []any{projectID}
	n := 2

	if f.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", n)
		args = append(args, string(*f.Status))
		n++
	}
	if f.AssigneeID != nil {
		query += fmt.Sprintf(" AND assignee_id = $%d", n)
		args = append(args, *f.AssigneeID)
	}
	query += " ORDER BY created_at ASC"

	var tasks []domain.Task
	err := r.db.SelectContext(ctx, &tasks, query, args...)
	if tasks == nil {
		tasks = []domain.Task{}
	}
	return tasks, err
}

func (r *taskRepo) Update(ctx context.Context, t *domain.Task) error {
	_, err := r.db.NamedExecContext(ctx, `
		UPDATE tasks
		SET title       = :title,
		    description = :description,
		    status      = :status,
		    priority    = :priority,
		    assignee_id = :assignee_id,
		    due_date    = :due_date,
		    updated_at  = :updated_at
		WHERE id = :id
	`, t)
	return err
}

func (r *taskRepo) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM tasks WHERE id = $1`, id)
	return err
}
