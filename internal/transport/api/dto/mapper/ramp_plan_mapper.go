package mapper

import (
	"backend/internal/application/common"
	"backend/internal/transport/api/dto/response"
)

func ToRampPlanResponse(rampPlan *common.RampPlanResult) response.RampPlanResponse {
	stages := make([]response.RampStage, 0, len(rampPlan.Stages))
	for _, stage := range rampPlan.Stages {
		stages = append(stages, response.RampStage{
			TrafficPercent: stage.TrafficPercent,
			MinExposures:   stage.MinExposures,
			MinSeconds:     stage.MinSeconds,
			Gates:          stage.Gates,
		})
	}
	return response.RampPlanResponse{
		ExperimentID: rampPlan.ExperimentID.String(),
		Enabled:      rampPlan.Enabled,
		Stages:       stages,
		Status:       string(rampPlan.Status),
		SafetyActions: response.RampSafetyAction{
			OnGuardrailFail: string(rampPlan.SafetyActions.OnGuardrailFail),
			OnDQFail:        string(rampPlan.SafetyActions.OnDQFail),
			OnGateFail:      string(rampPlan.SafetyActions.OnGateFail),
		},
		MetricID: rampPlan.MetricID.String(),
		DataReqs: response.RampDataRequirements{
			MinExposuresPerVariant: rampPlan.DataReqs.MinExposuresPerVariant,
			MinSecondsOnStage:      rampPlan.DataReqs.MinSecondsOnStage,
			MinExposuresTotal:      rampPlan.DataReqs.MinExposuresTotal,
		},
		CurrentStage:   rampPlan.CurrentStage,
		StageStartedAt: rampPlan.StageStartedAt,
		CreatedAt:      rampPlan.CreatedAt,
		UpdatedAt:      rampPlan.UpdatedAt,
	}
}

func ToRampPlanDecision(rampPlanDecision *common.RampPlanDecisionResult) response.RampPlanDecisionResponse {
	var manualOperator string
	if rampPlanDecision.ManualOperator != nil {
		manualOperator = rampPlanDecision.ManualOperator.String()
	}
	return response.RampPlanDecisionResponse{
		ID:             rampPlanDecision.ID.String(),
		ExperimentID:   rampPlanDecision.ExperimentID.String(),
		StageFrom:      rampPlanDecision.StageFrom,
		StageTo:        rampPlanDecision.StageTo,
		Action:         rampPlanDecision.Action,
		Reason:         rampPlanDecision.Reason,
		MetricID:       rampPlanDecision.MetricID.String(),
		MetricValue:    rampPlanDecision.MetricValue,
		DecidedAt:      rampPlanDecision.DecidedAt,
		DecidedBy:      rampPlanDecision.DecidedBy,
		ManualOperator: manualOperator,
	}
}
