package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/Soniraja17/taskflow-soniraja/backend/internal/domain"
	"github.com/Soniraja17/taskflow-soniraja/backend/internal/repository"
)

type ProjectService struct {
	projects repository.ProjectRepository
}

func NewProjectService(projects repository.ProjectRepository) *ProjectService {
	return &ProjectService{projects: projects}
}

func (s *ProjectService) Create(ctx context.Context, ownerID uuid.UUID, name string, desc *string) (*domain.Project, error) {
	p := &domain.Project{
		ID:          uuid.New(),
		Name:        name,
		Description: desc,
		OwnerID:     ownerID,
		CreatedAt:   time.Now().UTC(),
	}
	if err := s.projects.Create(ctx, p); err != nil {
		return nil, fmt.Errorf("create project: %w", err)
	}
	return p, nil
}

func (s *ProjectService) ListForUser(ctx context.Context, userID uuid.UUID) ([]domain.Project, error) {
	return s.projects.ListForUser(ctx, userID)
}

func (s *ProjectService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error) {
	p, err := s.projects.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, ErrNotFound
	}
	return p, nil
}

func (s *ProjectService) Update(ctx context.Context, userID, projectID uuid.UUID, name *string, desc *string) (*domain.Project, error) {
	p, err := s.projects.GetByID(ctx, projectID)
	if err != nil || p == nil {
		return nil, ErrNotFound
	}
	if p.OwnerID != userID {
		return nil, ErrForbidden
	}
	if name != nil {
		p.Name = *name
	}
	if desc != nil {
		p.Description = desc
	}
	if err := s.projects.Update(ctx, p); err != nil {
		return nil, fmt.Errorf("update project: %w", err)
	}
	return p, nil
}

func (s *ProjectService) Delete(ctx context.Context, userID, projectID uuid.UUID) error {
	p, err := s.projects.GetByID(ctx, projectID)
	if err != nil || p == nil {
		return ErrNotFound
	}
	if p.OwnerID != userID {
		return ErrForbidden
	}
	return s.projects.Delete(ctx, projectID)
}
