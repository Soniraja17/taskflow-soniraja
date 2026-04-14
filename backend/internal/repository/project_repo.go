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

type ProjectRepository interface {
	Create(ctx context.Context, p *domain.Project) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error)
	ListForUser(ctx context.Context, userID uuid.UUID) ([]domain.Project, error)
	Update(ctx context.Context, p *domain.Project) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type projectRepo struct{ db *sqlx.DB }

func NewProjectRepository(db *sqlx.DB) ProjectRepository {
	return &projectRepo{db: db}
}

func (r *projectRepo) Create(ctx context.Context, p *domain.Project) error {
	_, err := r.db.NamedExecContext(ctx, `
		INSERT INTO projects (id, name, description, owner_id, created_at)
		VALUES (:id, :name, :description, :owner_id, :created_at)
	`, p)
	if err != nil {
		return fmt.Errorf("create project: %w", err)
	}
	return nil
}

func (r *projectRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error) {
	var p domain.Project
	err := r.db.GetContext(ctx, &p, `SELECT * FROM projects WHERE id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get project: %w", err)
	}
	return &p, nil
}

func (r *projectRepo) ListForUser(ctx context.Context, userID uuid.UUID) ([]domain.Project, error) {
	var rows []domain.Project
	err := r.db.SelectContext(ctx, &rows, `
		SELECT DISTINCT p.*
		FROM projects p
		LEFT JOIN tasks t ON t.project_id = p.id
		WHERE p.owner_id = $1 OR t.assignee_id = $1
		ORDER BY p.created_at DESC
	`, userID)
	if rows == nil {
		rows = []domain.Project{}
	}
	return rows, err
}

func (r *projectRepo) Update(ctx context.Context, p *domain.Project) error {
	_, err := r.db.NamedExecContext(ctx, `
		UPDATE projects SET name = :name, description = :description
		WHERE id = :id
	`, p)
	return err
}

func (r *projectRepo) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM projects WHERE id = $1`, id)
	return err
}
