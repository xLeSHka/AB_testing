package interfaces

import (
	"context"

	"backend/internal/application/command"
	"backend/internal/application/query"
)

type MetricService interface {
	CreateMetric(createMetricCommand *command.CreateMetricCommand) (*command.CreateMetricCommandResult, error)
	GetMetricByID(getMetricByID *query.GetMetricByID) (*query.GetMetricByIDResult, error)
	GetMetricsByExperiment(getMetricsByExperimentQuery *query.GetMetricsByExperimentQuery) (*query.GetMetricsByExperimentResult, error)
	GetAllMetrics(ctx context.Context) (*query.GetAllMetricsQueryResult, error)
	UpdateMetric(updateMetricCommand *command.UpdateMetricCommand) (*command.UpdateMetricCommandResult, error)
	DeleteMetric(deleteMetricCommand *command.DeleteMetricCommand) error
}
