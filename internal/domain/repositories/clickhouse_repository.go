package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"

	"backend/internal/domain/entities"
)

type ClickhouseRepository interface {
	InsertBatch(ctx context.Context, events []entities.Event) error

	GetMetricRatio(ctx context.Context, experimentID uuid.UUID, metric entities.Metric, start, end time.Time, segment, interval string, intervalValue int) (map[string]float64, []entities.TimeSeriesPoint, map[string]map[string]float64, error)
	GetMetricCount(ctx context.Context, experimentID uuid.UUID, metric entities.Metric, start, end time.Time, segment, interval string, intervalValue int) (map[string]int64, []entities.TimeSeriesPoint, map[string]map[string]int64, error)
	GetMetricAverage(ctx context.Context, experimentID uuid.UUID, metric entities.Metric, start, end time.Time, segment, interval string, intervalValue int) (map[string]float64, []entities.TimeSeriesPoint, map[string]map[string]float64, error)
	GetMetricValue(ctx context.Context, experimentID uuid.UUID, metric entities.Metric, start, end time.Time, segment, interval string, intervalValue int) (map[string]float64, []entities.TimeSeriesPoint, map[string]map[string]float64, error)
	GetMetricPercentile(ctx context.Context, experimentID uuid.UUID, metric entities.Metric, start, end time.Time, segment, interval string, intervalValue int) (map[string]float64, []entities.TimeSeriesPoint, map[string]map[string]float64, error)

	GetTrafficDistribution(ctx context.Context, experimentID uuid.UUID, start, end time.Time, eventType string) (map[string]int64, error)
	GetVariantStats(ctx context.Context, experimentID uuid.UUID, variantName string, start, end time.Time) (users, events int64, err error)
}
