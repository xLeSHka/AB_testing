package command

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/application/common"
	"backend/internal/domain/entities"
)

type CreateGuardrailCommand struct {
	Ctx           context.Context
	ExperimentID  uuid.UUID
	Enabled       bool
	MetricID      uuid.UUID
	UserID        uuid.UUID
	Direction     entities.GuardrailDirection
	Threshold     float64
	WindowSeconds int
	Action        entities.GuardrailAction
}
type CreateGuardrailCommandResult struct {
	Result *common.GuardrailResult
}
type UpdateGuardrailCommand struct {
	Ctx           context.Context
	ID            uuid.UUID
	UserID        uuid.UUID
	Enabled       bool
	ExperimentID  uuid.UUID
	MetricID      uuid.UUID
	Direction     entities.GuardrailDirection
	Threshold     float64
	WindowSeconds int
	Action        entities.GuardrailAction
}
type UpdateGuardrailCommandResult struct {
	Result *common.GuardrailResult
}
type DeleteGuardrailCommand struct {
	Ctx          context.Context
	ID           uuid.UUID
	ExperimentID uuid.UUID
}
