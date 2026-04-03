package repositories

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/domain/entities"
)

type MetricRepository interface {
	Create(ctx context.Context, metric *entities.Metric) error
	GetByID(ctx context.Context, id, experimentID uuid.UUID) (*entities.Metric, error)
	GetByExperiment(ctx context.Context, experimentID uuid.UUID) ([]*entities.Metric, error)
	GetAllMetrics(ctx context.Context) ([]*entities.Metric, error)
	Update(ctx context.Context, metric *entities.Metric) error
	Delete(ctx context.Context, id, experimentID uuid.UUID) error
}
