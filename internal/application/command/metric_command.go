package command

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/application/common"
	"backend/internal/domain/entities"
)

type CreateMetricCommand struct {
	Ctx                 context.Context
	Name                string
	NumeratorEvent      string
	DenominatorEvent    string
	ValueProperty       string
	MetricType          entities.MetricType
	Percentile          float64
	RequiresAttribution bool
	ExperimentID        uuid.UUID
}
type CreateMetricCommandResult struct {
	Result *common.MetricResult
}

type UpdateMetricCommand struct {
	Ctx                 context.Context
	ID                  uuid.UUID
	Name                string
	NumeratorEvent      string
	DenominatorEvent    string
	ValueProperty       string
	MetricType          entities.MetricType
	Percentile          float64
	RequiresAttribution bool
	ExperimentID        uuid.UUID
}
type UpdateMetricCommandResult struct {
	Result *common.MetricResult
}
type DeleteMetricCommand struct {
	Ctx          context.Context
	ID           uuid.UUID
	ExperimentID uuid.UUID
}
