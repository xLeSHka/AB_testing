package mapper

import (
	"backend/internal/application/common"
	"backend/internal/transport/api/dto/response"
)

func ToGuardrailResponse(entity *common.GuardrailResult) response.GuardrailResponse {
	return response.GuardrailResponse{
		ID:            entity.ID.String(),
		ExperimentID:  entity.ExperimentID.String(),
		MetricID:      entity.MetricID.String(),
		Threshold:     entity.Threshold,
		Enabled:       entity.Enabled,
		Direction:     string(entity.Direction),
		WindowSeconds: entity.WindowSeconds,
		Action:        string(entity.Action),
		CreatedAt:     entity.CreatedAt,
		UpdatedAt:     entity.UpdatedAt,
	}
}

func ToGuardrailIncident(entity *common.GuardrailIncidentResult) response.GuardrailIncidentResponse {
	return response.GuardrailIncidentResponse{
		ID:            entity.ID.String(),
		ExperimentID:  entity.ExperimentID.String(),
		GuardrailID:   entity.GuardrailID.String(),
		MetricID:      entity.MetricID.String(),
		Threshold:     entity.Threshold,
		Direction:     string(entity.Direction),
		WindowSeconds: entity.WindowSeconds,
		Action:        string(entity.Action),
		MetricValue:   entity.MetricValue,
		TriggeredAt:   entity.TriggeredAt,
		VariantName:   entity.VariantName,
	}
}
