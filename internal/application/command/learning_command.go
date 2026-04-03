package command

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/application/common"
	"backend/internal/domain/entities"
)

type CreateLearningCommand struct {
	Ctx          context.Context
	ExperimentID uuid.UUID
	Reason       string
	Hypothesis   string
	MetricID     uuid.UUID
	Result       entities.LearningResult
	Action       entities.LearningAction
	Outcome      string
	Insights     string
	CreatedBy    uuid.UUID
}
type CreateLearningCommandResult struct {
	Result *common.LearningResult
}
type UpdateLearningCommand struct {
	Ctx          context.Context
	ExperimentID uuid.UUID
	Reason       string
	Hypothesis   string
	MetricID     uuid.UUID
	Result       entities.LearningResult
	Action       entities.LearningAction
	Outcome      string
	Insights     string
	CreatedBy    uuid.UUID
}
type UpdateLearningCommandResult struct {
	Result *common.LearningResult
}
