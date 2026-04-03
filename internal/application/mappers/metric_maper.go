package mappers

import (
	"backend/internal/application/common"
	"backend/internal/domain/entities"
)

func NewMetricFromEntity(entity *entities.Metric) *common.MetricResult {
	return &common.MetricResult{
		ID:                  entity.ID,
		Name:                entity.Name,
		MetricType:          entity.Type,
		NumeratorEvent:      entity.NumeratorEvent,
		DenominatorEvent:    entity.DenominatorEvent,
		ValueProperty:       entity.ValueProperty,
		Percentile:          entity.Percentile,
		RequiresAttribution: entity.RequiresAttribution,
		ExperimentID:        entity.ExperimentID,
		CreatedAt:           entity.CreatedAt,
		UpdatedAt:           entity.UpdatedAt,
	}
}
