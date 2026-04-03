package mappers

import (
	"backend/internal/application/common"
	"backend/internal/domain/entities"
)

func NewGuardrailResultFromEntity(entity *entities.Guardrail) *common.GuardrailResult {
	return &common.GuardrailResult{
		ID:            entity.ID,
		ExperimentID:  entity.ExperimentID,
		UserID:        entity.UserID,
		MetricID:      entity.MetricID,
		Enabled:       entity.Enabled,
		Threshold:     entity.Threshold,
		Direction:     entity.Direction,
		WindowSeconds: entity.WindowSeconds,
		Action:        entity.Action,
		CreatedAt:     entity.CreatedAt,
		UpdatedAt:     entity.UpdatedAt,
	}
}

func NewGuardrailIncidentFromEntity(entity *entities.GuardrailIncident) *common.GuardrailIncidentResult {
	return &common.GuardrailIncidentResult{
		ID:            entity.ID,
		ExperimentID:  entity.ExperimentID,
		MetricID:      entity.MetricID,
		Direction:     entity.Direction,
		TriggeredAt:   entity.TriggeredAt,
		MetricValue:   entity.MetricValue,
		Threshold:     entity.Threshold,
		WindowSeconds: entity.WindowSeconds,
		Action:        entity.Action,
		VariantName:   entity.VariantName,
	}
}
