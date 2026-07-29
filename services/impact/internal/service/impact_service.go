package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"impact/internal/models"
	"impact/internal/repository"
)

type ImpactService struct {
	repo *repository.Repository
}

func NewImpactService(repo *repository.Repository) *ImpactService {
	return &ImpactService{repo: repo}
}

func (s *ImpactService) CreateImpact(ctx context.Context, req models.ImpactRequest) (models.Impact, error) {
	severity, score := CalculateSeverity(req.BusinessImpact, req.ServicesAffected, req.UsersAffected)
	impact := models.Impact{
		ID:               uuid.NewString(),
		IncidentID:       req.IncidentID,
		Severity:         severity,
		BusinessImpact:   req.BusinessImpact,
		ServicesAffected: req.ServicesAffected,
		UsersAffected:    req.UsersAffected,
		CalculatedScore:  score,
		CreatedAt:        time.Now().UTC(),
	}

	if err := s.repo.SaveImpactResult(ctx, impact); err != nil {
		return models.Impact{}, err
	}

	return impact, nil
}

func (s *ImpactService) GetImpact(ctx context.Context, id string) (models.Impact, error) {
	return s.repo.GetImpact(ctx, id)
}

func (s *ImpactService) GetAllImpacts(ctx context.Context) ([]models.Impact, error) {
	return s.repo.GetAllImpacts(ctx)
}

func (s *ImpactService) DeleteImpact(ctx context.Context, id string) error {
	return s.repo.DeleteImpact(ctx, id)
}
