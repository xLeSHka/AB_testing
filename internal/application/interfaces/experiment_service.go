package interfaces

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/application/command"
	"backend/internal/application/query"
)

type ExperimentService interface {
	CreateExperiment(experimentCommand *command.CreateExperimentCommand) (*command.CreateExperimentCommandResult, error)
	GetExperimentById(getExperimentByIDQuery *query.GetExperimentByIDQuery) (*query.GetExperimentByIDQueryResult, error)
	GetAllExperiments(getAll *query.GetAllExperimentsQuery) (*query.GetAllExperimentsQueryResult, error)
	UpdateExperiment(experimentCommand *command.UpdateExperimentCommand) (*command.UpdateExperimentCommandResult, error)
	UpdateExperimentSalt(experimentCommand *command.UpdateExperimentSaltCommand) (*command.UpdateExperimentSaltCommandResult, error)
	UpdateExperimentStatus(experimentCommand *command.UpdateExperimentStatusCommand) (*command.UpdateExperimentStatusCommandResult, error)
	AddTargetingField(targetingFieldCommand *command.AddTargetingFieldCommand) (*command.AddTargetingFieldCommandResult, error)
	RemoveTargetingField(targetingFieldCommand *command.RemoveTargetingFieldCommand) (*command.RemoveTargetingFieldCommandResult, error)
	GetTargetingFields(ctx context.Context) (*query.GetTargetingFieldsQueryResult, error)
	GetAllExperimentVersions(experimentVersionCommand *query.GetAllExperimentVersionsQuery) (*query.GetAllExperimentVersionsQueryResult, error)
	GetExperimentVersionById(experimentVersionCommand *query.GetExperimentVersionByIdQuery) (*query.GetExperimentVersionByIdQueryResult, error)
	GetRuntimeDecide(getRuntimeDecideQuery *query.GetRuntimeDecideQuery) (*query.GetRuntimeDecideResult, error)
	FindFreeSlot(ctx context.Context, layerID string, id uuid.UUID, widthPercent int) (int, int, error)
	UpdateAudiencePercent(updateAudiencePercentCommand *command.UpdateAudiencePercentCommand) (*command.UpdateAudiencePercentCommandResult, error)
}
