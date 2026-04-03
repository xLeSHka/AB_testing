package mapper

import (
	"backend/internal/application/common"
	"backend/internal/transport/api/dto/response"
)

func ToMetricResponse(entity *common.MetricResult) response.MetricResponse {
	return response.MetricResponse{
		ID:                  entity.ID.String(),
		ExperimentID:        entity.ExperimentID.String(),
		Name:                entity.Name,
		NumeratorEvent:      entity.NumeratorEvent,
		DenominatorEvent:    entity.DenominatorEvent,
		ValueProperty:       entity.ValueProperty,
		MetricType:          string(entity.MetricType),
		Percentile:          entity.Percentile,
		RequiresAttribution: entity.RequiresAttribution,
		CreatedAt:           entity.CreatedAt,
		UpdatedAt:           entity.UpdatedAt,
	}
}
