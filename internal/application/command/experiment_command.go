package command

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/application/common"
	"backend/internal/domain/entities"
)

type CreateExperimentCommand struct {
	Ctx               context.Context
	OwnerID           uuid.UUID
	FlagKey           string
	Description       string
	Salt              string
	Name              string
	LayerID           string
	LayerAllocPercent int
	Targeting         string
	AudiencePercent   int
	Variants          []*entities.Variant
}
type CreateExperimentCommandResult struct {
	Result *common.ExperimentResult
}
type UpdateExperimentCommand struct {
	Ctx               context.Context
	ChangedBy         uuid.UUID
	ID                uuid.UUID
	Description       string
	Name              string
	LayerID           *string
	LayerAllocPercent *int
	Targeting         *string
	AudiencePercent   *int
	Variants          []*entities.Variant
}
type UpdateExperimentCommandResult struct {
	Result *common.ExperimentResult
}
type UpdateExperimentStatusCommand struct {
	Ctx       context.Context
	ChangedBy uuid.UUID
	ID        uuid.UUID
	Status    entities.Status
	Reason    string
}
type UpdateExperimentStatusCommandResult struct {
	Result *common.ExperimentResult
}
type UpdateExperimentSaltCommand struct {
	Ctx       context.Context
	ChangedBy uuid.UUID
	Salt      string
	ID        uuid.UUID
}
type UpdateExperimentSaltCommandResult struct {
	Result *common.ExperimentResult
}
type AddTargetingFieldCommand struct {
	Ctx            context.Context
	TargetingField *entities.TargetingField
}
type RemoveTargetingFieldCommand struct {
	Ctx            context.Context
	TargetingField []string
}
type AddTargetingFieldCommandResult struct {
	Results *common.TargetingFieldResult
}
type RemoveTargetingFieldCommandResult struct {
	Results *common.TargetingFieldResult
}
type CreateLayersCommand struct {
	Ctx    context.Context
	Layers []*entities.Layer
}
type DeleteLayersCommand struct {
	Ctx    context.Context
	Layers []string
}
type DeleteLayerCommandResult struct {
	Layers []*entities.Layer
}
type CreateLayerCommandResult struct {
	Layers []*entities.Layer
}
type UpdateAudiencePercentCommand struct {
	Ctx          context.Context
	ExperimentID uuid.UUID
	Percent      float64
	Reason       string
	ChangedBy    uuid.UUID
}
type UpdateAudiencePercentCommandResult struct {
	Result *common.ExperimentResult
}
