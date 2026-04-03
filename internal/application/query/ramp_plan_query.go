package query

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/application/common"
	"backend/internal/domain/entities"
)

type GetRampPlanByExperimentIDQuery struct {
	Ctx          context.Context
	ExperimentID uuid.UUID
}
type GetRampPlanByExperimentIDQueryResult struct {
	Result *common.RampPlanResult
}

type GetRampPlanDecisionsQuery struct {
	Ctx          context.Context
	ExperimentID uuid.UUID
}
type GetRampPlanDecisionsQueryResult struct {
	Result []*common.RampPlanDecisionResult
}
type GetRampPlansQuery struct {
	Status           entities.RampPlanStatus
	Enable           *bool
	ExperimentStatus entities.Status
	Ctx              context.Context
}
type GetRampPlansQueryResult struct {
	Result []*common.RampPlanResult
}
