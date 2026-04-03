package command

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/application/common"
	"backend/internal/domain/entities"
)

type CreateRampPlanCommand struct {
	Ctx           context.Context
	ExperimentID  uuid.UUID
	Enabled       bool
	UserID        uuid.UUID
	Stages        []entities.RampStage
	SafetyActions entities.RampSafetyAction
	MetricID      uuid.UUID
	DataReqs      entities.RampDataRequirements
}
type CreateRampPlanCommandResult struct {
	Result *common.RampPlanResult
}
type OverrideStageCommand struct {
	Ctx          context.Context
	ExperimentID uuid.UUID
	TargetStage  int
	OperatorID   uuid.UUID
	Reason       string
}
type OverrideStageCommandResult struct {
	Result *common.RampPlanResult
}
type UpdateRampPlanCommand struct {
	Ctx           context.Context
	ExperimentID  uuid.UUID
	Enabled       bool
	Status        entities.RampPlanStatus
	Stages        []entities.RampStage
	SafetyActions entities.RampSafetyAction
	MetricID      uuid.UUID
	DataReqs      entities.RampDataRequirements
}
type UpdateRampPlanCommandResult struct {
	Result *common.RampPlanResult
}
type UpdateRampPlanStatusCommand struct {
	Ctx          context.Context
	ExperimentID uuid.UUID
	Enabled      bool
	Status       entities.RampPlanStatus
	OperatorID   uuid.UUID
}
type UpdateRampPlanStatusCommandResult struct {
	Result *common.RampPlanResult
}
type EvaluateRampStepCommand struct {
	Ctx  context.Context
	Plan *entities.RampPlan
}
type EvaluateRampStepCommandResult struct {
	Result *common.RampPlanResult
}
