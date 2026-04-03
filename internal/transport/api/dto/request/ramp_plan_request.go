package request

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/application/command"
	"backend/internal/application/query"
	"backend/internal/domain/entities"
	"backend/internal/transport/api/dto/response"
)

type CreateRampPlanRequest struct {
	SpecifiedRequest
	Enabled       *bool                         `json:"enabled" validate:"required"`
	Stages        []response.RampStage          `json:"stages" validate:"required,gte=1,dive"`
	SafetyActions response.RampSafetyAction     `json:"safety_actions" validate:"required"`
	MetricID      string                        `json:"metric_id" mod:"trim" validate:"required"`
	DataReqs      response.RampDataRequirements `json:"data_reqs" validate:"required"`
}

func (req *CreateRampPlanRequest) ToCreateRampPlanCommand(userID uuid.UUID, ctx context.Context) (*command.CreateRampPlanCommand, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid experiment id",
			Err:     entities.ErrInvalidValue,
		}
	}
	metricID, err := uuid.Parse(req.MetricID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid metric id",
			Err:     entities.ErrInvalidValue,
		}
	}
	stages := make([]entities.RampStage, 0, len(req.Stages))
	for _, stage := range req.Stages {
		stages = append(stages, entities.RampStage{
			TrafficPercent: stage.TrafficPercent,
			MinExposures:   stage.MinExposures,
			MinSeconds:     stage.MinSeconds,
			Gates:          stage.Gates,
		})
	}
	onGuardrailFail, ok := entities.GuardrailActions[entities.GuardrailAction(req.SafetyActions.OnGuardrailFail)]
	if !ok {
		return nil, &entities.DomainError{
			Message: "invalid on-guardrail fail action",
			Err:     entities.ErrInvalidValue,
		}
	}
	onDQFail, ok := entities.GuardrailActions[entities.GuardrailAction(req.SafetyActions.OnDQFail)]
	if !ok {
		return nil, &entities.DomainError{
			Message: "invalid on-duq fail action",
			Err:     entities.ErrInvalidValue,
		}
	}
	onGateFail, ok := entities.GuardrailActions[entities.GuardrailAction(req.SafetyActions.OnGateFail)]
	if !ok {
		return nil, &entities.DomainError{
			Message: "invalid on-gate fail action",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &command.CreateRampPlanCommand{
		Ctx:          ctx,
		ExperimentID: id,
		Enabled:      *req.Enabled,
		Stages:       stages,
		MetricID:     metricID,
		UserID:       userID,
		SafetyActions: entities.RampSafetyAction{
			OnGuardrailFail: onGuardrailFail,
			OnDQFail:        onDQFail,
			OnGateFail:      onGateFail,
		},
		DataReqs: entities.RampDataRequirements{
			MinExposuresPerVariant: req.DataReqs.MinExposuresPerVariant,
			MinSecondsOnStage:      req.DataReqs.MinSecondsOnStage,
			MinExposuresTotal:      req.DataReqs.MinExposuresTotal,
		},
	}, nil
}

type GetRampPlanByExperimentIDRequest struct {
	SpecifiedRequest
}

func (req *GetRampPlanByExperimentIDRequest) ToGetRampPlanByExperimentIDQuery(ctx context.Context) (*query.GetRampPlanByExperimentIDQuery, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid experiment id",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &query.GetRampPlanByExperimentIDQuery{
		Ctx:          ctx,
		ExperimentID: id,
	}, nil
}

type GetRampPlanDecisionsRequest struct {
	SpecifiedRequest
}

func (req *GetRampPlanDecisionsRequest) ToGetRampPlanDecisionsCommand(ctx context.Context) (*query.GetRampPlanDecisionsQuery, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid experiment id",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &query.GetRampPlanDecisionsQuery{
		Ctx:          ctx,
		ExperimentID: id,
	}, nil
}

type UpdateRampPlanRequest struct {
	SpecifiedRequest
	Enabled       *bool                         `json:"enabled"  validate:"required"`
	Stages        []response.RampStage          `json:"stages" validate:"required,gte=1,dive"`
	SafetyActions response.RampSafetyAction     `json:"safety_actions" validate:"required"`
	MetricID      string                        `json:"metric_id" mod:"trim" validate:"required"`
	DataReqs      response.RampDataRequirements `json:"data_reqs" validate:"required"`
}

func (req *UpdateRampPlanRequest) ToUpdateRampPlanCommand(ctx context.Context) (*command.UpdateRampPlanCommand, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid experiment id",
			Err:     entities.ErrInvalidValue,
		}
	}
	metricID, err := uuid.Parse(req.MetricID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid metric id",
			Err:     entities.ErrInvalidValue,
		}
	}
	stages := make([]entities.RampStage, 0, len(req.Stages))
	for _, stage := range req.Stages {
		stages = append(stages, entities.RampStage{
			TrafficPercent: stage.TrafficPercent,
			MinExposures:   stage.MinExposures,
			MinSeconds:     stage.MinSeconds,
			Gates:          stage.Gates,
		})
	}
	onGuardrailFail, ok := entities.GuardrailActions[entities.GuardrailAction(req.SafetyActions.OnGuardrailFail)]
	if !ok {
		return nil, &entities.DomainError{
			Message: "invalid on-guardrail fail action",
			Err:     entities.ErrInvalidValue,
		}
	}
	onDQFail, ok := entities.GuardrailActions[entities.GuardrailAction(req.SafetyActions.OnDQFail)]
	if !ok {
		return nil, &entities.DomainError{
			Message: "invalid on-duq fail action",
			Err:     entities.ErrInvalidValue,
		}
	}
	onGateFail, ok := entities.GuardrailActions[entities.GuardrailAction(req.SafetyActions.OnGateFail)]
	if !ok {
		return nil, &entities.DomainError{
			Message: "invalid on-gate fail action",
			Err:     entities.ErrInvalidValue,
		}
	}
	var status entities.RampPlanStatus
	if *req.Enabled {
		status = entities.RampPlanStatusActive
	} else {
		status = entities.RampPlanStatusPaused
	}
	return &command.UpdateRampPlanCommand{
		Ctx:          ctx,
		ExperimentID: id,
		Enabled:      *req.Enabled,
		Stages:       stages,
		MetricID:     metricID,
		Status:       status,
		SafetyActions: entities.RampSafetyAction{
			OnGuardrailFail: onGuardrailFail,
			OnDQFail:        onDQFail,
			OnGateFail:      onGateFail,
		},
		DataReqs: entities.RampDataRequirements{
			MinExposuresPerVariant: req.DataReqs.MinExposuresPerVariant,
			MinSecondsOnStage:      req.DataReqs.MinSecondsOnStage,
			MinExposuresTotal:      req.DataReqs.MinExposuresTotal,
		},
	}, nil
}

type PauseRampPlanRequest struct {
	SpecifiedRequest
}

func (req *PauseRampPlanRequest) ToPauseRampPlanCommand(userID uuid.UUID, ctx context.Context) (*command.UpdateRampPlanStatusCommand, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid experiment id",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &command.UpdateRampPlanStatusCommand{
		Ctx:          ctx,
		ExperimentID: id,
		Enabled:      false,
		Status:       entities.RampPlanStatusPaused,
		OperatorID:   userID,
	}, nil
}

type UpdateRampStatus struct {
	SpecifiedRequest
	Enabled *bool  `json:"enabled" validate:"required"`
	Status  string `json:"status" validate:"required"`
}

func (req *UpdateRampStatus) ToUpdateRampStatus(ctx context.Context) (*command.UpdateRampPlanStatusCommand, error) {
	if _, ok := entities.RampPlanStatuses[entities.RampPlanStatus(req.Status)]; !ok {
		return nil, &entities.DomainError{
			Message: "invalid ramp status",
			Err:     entities.ErrInvalidValue,
		}
	}
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid experiment id",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &command.UpdateRampPlanStatusCommand{
		Ctx:          ctx,
		ExperimentID: id,
		Enabled:      *req.Enabled,
		Status:       entities.RampPlanStatus(req.Status),
	}, nil
}

type ResumeRampPlanRequest struct {
	SpecifiedRequest
}

func (req *ResumeRampPlanRequest) ToResumeRampPlanCommand(userID uuid.UUID, ctx context.Context) (*command.UpdateRampPlanStatusCommand, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid experiment id",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &command.UpdateRampPlanStatusCommand{
		Ctx:          ctx,
		ExperimentID: id,
		Enabled:      true,
		Status:       entities.RampPlanStatusActive,
		OperatorID:   userID,
	}, nil
}

type OverrideStageRequest struct {
	SpecifiedRequest
	TargetStage int `json:"-" query:"targetStage" mod:"trim" validate:"required"`
}

func (req *OverrideStageRequest) ToOverrideStageCommand(userID uuid.UUID, ctx context.Context) (*command.OverrideStageCommand, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid experiment id",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &command.OverrideStageCommand{
		Ctx:          ctx,
		ExperimentID: id,
		TargetStage:  req.TargetStage,
		OperatorID:   userID,
		Reason:       "manual override stage",
	}, nil
}
