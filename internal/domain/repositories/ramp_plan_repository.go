package repositories

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/domain/entities"
)

type RampPlanRepository interface {
	Create(ctx context.Context, plan *entities.RampPlan) error
	GetByExperimentID(ctx context.Context, experimentID uuid.UUID) (*entities.RampPlan, error)
	GetPlans(ctx context.Context, enabled *bool, status entities.RampPlanStatus, experimentStatus entities.Status) ([]*entities.RampPlan, error)
	UpdateCurrentStage(ctx context.Context, rampPlan *entities.RampPlan) error
	UpdateRampPlanStatus(ctx context.Context, rampPlan *entities.RampPlan) error
	UpdateRampPlan(ctx context.Context, rampPlan *entities.RampPlan) error
	RecordDecision(ctx context.Context, decision *entities.RampDecision) error
	GetDecisions(ctx context.Context, experimentID uuid.UUID) ([]*entities.RampDecision, error)
}
