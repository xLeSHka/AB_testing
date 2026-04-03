package mappers

import (
	"backend/internal/application/common"
	"backend/internal/domain/entities"
)

func NewLearningFromEntity(entity *entities.ExperimentLearning) *common.LearningResult {
	return &common.LearningResult{
		ExperimentID:   entity.ExperimentID,
		Hypothesis:     entity.Hypothesis,
		MetricID:       entity.MetricID,
		Result:         entity.Result,
		Reason:         entity.Reason,
		Action:         entity.Action,
		Outcome:        entity.Outcome,
		Insights:       entity.Insights,
		FlagKey:        entity.FlagKey,
		Target:         entity.Target,
		LayerID:        entity.LayerID,
		GuardrailsUsed: entity.GuardrailsUsed,
		MetricTypes:    entity.MetricTypes,
		CreatedBy:      entity.CreatedBy,
		CreatedAt:      entity.CreatedAt,
		UpdatedAt:      entity.UpdatedAt,
	}
}

func NewLearningVersionFromEntity(entity *entities.LearningVersion) *common.LearningVersionResult {
	if entity == nil {
		return nil
	}
	return &common.LearningVersionResult{
		ID:           entity.ID,
		ExperimentID: entity.ExperimentID,
		ChangedBy:    entity.CreatedBy,
		ChangedAt:    entity.CreatedAt,
		ChangeReason: entity.ChangeReason,
		Snapshot:     entity.Snapshot,
	}
}
