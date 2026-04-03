package query

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/application/common"
)

type GetMetricByID struct {
	Ctx          context.Context
	MetricID     uuid.UUID
	ExperimentID uuid.UUID
}
type GetMetricByIDResult struct {
	Result *common.MetricResult
}
type GetMetricsByExperimentQuery struct {
	Ctx          context.Context
	ExperimentID uuid.UUID
}
type GetMetricsByExperimentResult struct {
	Result []*common.MetricResult
}
type GetAllMetricsQueryResult struct {
	Result []*common.MetricResult
}
