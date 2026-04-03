package interfaces

import (
	"backend/internal/application/command"
	"backend/internal/application/query"
)

type RampService interface {
	CreateRampPlan(createCommand *command.CreateRampPlanCommand) (*command.CreateRampPlanCommandResult, error)
	UpdateRampPlan(updateCommand *command.UpdateRampPlanCommand) (*command.UpdateRampPlanCommandResult, error)
	UpdateRampPlanStatus(updateCommand *command.UpdateRampPlanStatusCommand) (*command.UpdateRampPlanStatusCommandResult, error)
	GetRampPlanByExperimentID(getQuery *query.GetRampPlanByExperimentIDQuery) (*query.GetRampPlanByExperimentIDQueryResult, error)
	GetRampDecisions(getQuery *query.GetRampPlanDecisionsQuery) (*query.GetRampPlanDecisionsQueryResult, error)
	OverrideStage(updateCommand *command.OverrideStageCommand) (*command.OverrideStageCommandResult, error)
	EvaluateRampStep(evaluateCommand *command.EvaluateRampStepCommand) (*command.EvaluateRampStepCommandResult, error)
}
