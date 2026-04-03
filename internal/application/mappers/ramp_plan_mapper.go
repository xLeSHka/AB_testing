package mappers

import (
	"backend/internal/application/common"
	"backend/internal/domain/entities"
)

func NewRampPlanFromEntity(entity *entities.RampPlan) *common.RampPlanResult {
	return &common.RampPlanResult{
		ExperimentID:   entity.ExperimentID,
		Enabled:        entity.Enabled,
		Status:         entity.Status,
		Stages:         entity.Stages,
		UserID:         entity.UserID,
		SafetyActions:  entity.SafetyActions,
		MetricID:       entity.MetricID,
		DataReqs:       entity.DataReqs,
		CurrentStage:   entity.CurrentStage,
		StageStartedAt: entity.StageStartedAt,
		CreatedAt:      entity.CreatedAt,
		UpdatedAt:      entity.UpdatedAt,
	}
}

func NewRampPlanDecisionFromEntity(entity *entities.RampDecision) *common.RampPlanDecisionResult {
	return &common.RampPlanDecisionResult{
		ID:             entity.ID,
		ExperimentID:   entity.ExperimentID,
		StageFrom:      entity.StageFrom,
		StageTo:        entity.StageTo,
		Action:         entity.Action,
		MetricID:       entity.MetricID,
		Reason:         entity.Reason,
		MetricValue:    entity.MetricValue,
		DecidedAt:      entity.DecidedAt,
		DecidedBy:      entity.DecidedBy,
		ManualOperator: entity.ManualOperator,
	}
}
