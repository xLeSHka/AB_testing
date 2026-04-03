package request

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/application/command"
	"backend/internal/application/query"
	"backend/internal/domain/entities"
)

type GuardrailSpecifiedRequest struct {
	GuardrailID string `json:"-" param:"guardrailId" mod:"trim" validate:"required"`
}
type CreateGuardrailRequest struct {
	SpecifiedRequest
	Enabled       bool    `json:"enabled" validate:"omitempty"`
	MetricID      string  `json:"metric_id" mod:"trim" validate:"required"`
	Threshold     float64 `json:"threshold"  validate:"required,gt=0"`
	Direction     string  `json:"direction" mod:"trim" validate:"required"`
	WindowSeconds int     `json:"window_seconds" validate:"required,gt=0"`
	Action        string  `json:"action" validate:"required"`
}

func (req *CreateGuardrailRequest) ToCreateGuardrailCommand(userID uuid.UUID, ctx context.Context) (*command.CreateGuardrailCommand, error) {
	action, ok := entities.GuardrailActions[entities.GuardrailAction(req.Action)]
	if !ok {
		return nil, &entities.DomainError{
			Message: "Guardrail action not found",
			Err:     entities.ErrInvalidValue,
		}
	}
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	metricID, err := uuid.Parse(req.MetricID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "Metric ID is not valid",
			Err:     entities.ErrInvalidValue,
		}
	}
	if _, ok := entities.Directions[entities.GuardrailDirection(req.Direction)]; !ok {
		return nil, &entities.DomainError{
			Message: "Invalid direction",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &command.CreateGuardrailCommand{
		Ctx:           ctx,
		ExperimentID:  id,
		Enabled:       req.Enabled,
		UserID:        userID,
		MetricID:      metricID,
		Threshold:     req.Threshold,
		Direction:     entities.GuardrailDirection(req.Direction),
		WindowSeconds: req.WindowSeconds,
		Action:        action,
	}, nil
}

type GetGuardrailByIDRequest struct {
	GuardrailSpecifiedRequest
	SpecifiedRequest
}

func (req *GetGuardrailByIDRequest) ToGetGuardrailByIDQuery(ctx context.Context) (*query.GetGuardrailByIDQuery, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	guardrailID, err := uuid.Parse(req.GuardrailID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &query.GetGuardrailByIDQuery{
		Ctx:          ctx,
		ExperimentID: id,
		ID:           guardrailID,
	}, nil
}

type UpdateGuardrailRequest struct {
	SpecifiedRequest
	GuardrailSpecifiedRequest
	Enabled       bool    `json:"enabled"  validate:"omitempty"`
	MetricID      string  `json:"metric_id" mod:"trim" validate:"required"`
	Direction     string  `json:"direction" mod:"trim" validate:"required"`
	Threshold     float64 `json:"threshold"  validate:"required,gt=0"`
	WindowSeconds int     `json:"window_seconds" validate:"required,gt=0"`
	Action        string  `json:"action" validate:"required"`
}

func (req *UpdateGuardrailRequest) ToUpdateGuardrailCommand(userID uuid.UUID, ctx context.Context) (*command.UpdateGuardrailCommand, error) {
	action, ok := entities.GuardrailActions[entities.GuardrailAction(req.Action)]
	if !ok {
		return nil, &entities.DomainError{
			Message: "Guardrail action not found",
			Err:     entities.ErrInvalidValue,
		}
	}
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	guardrailID, err := uuid.Parse(req.GuardrailID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	metricID, err := uuid.Parse(req.MetricID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "Metric ID is not valid",
			Err:     entities.ErrInvalidValue,
		}
	}
	if _, ok := entities.Directions[entities.GuardrailDirection(req.Direction)]; !ok {
		return nil, &entities.DomainError{
			Message: "Invalid direction",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &command.UpdateGuardrailCommand{
		Ctx:           ctx,
		ID:            guardrailID,
		UserID:        userID,
		ExperimentID:  id,
		Enabled:       req.Enabled,
		MetricID:      metricID,
		Direction:     entities.GuardrailDirection(req.Direction),
		Threshold:     req.Threshold,
		WindowSeconds: req.WindowSeconds,
		Action:        action,
	}, nil
}

type DeleteGuardrailRequest struct {
	GuardrailSpecifiedRequest
	SpecifiedRequest
}

func (req *DeleteGuardrailRequest) ToDeleteGuardrailCommand(ctx context.Context) (*command.DeleteGuardrailCommand, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	guardrailID, err := uuid.Parse(req.GuardrailID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &command.DeleteGuardrailCommand{
		Ctx:          ctx,
		ExperimentID: id,
		ID:           guardrailID,
	}, nil
}

type GetListGuardrailsRequest struct {
	SpecifiedRequest
	Enabled *bool `json:"-" query:"enabled" validate:"omitempty"`
}

func (req *GetListGuardrailsRequest) ToGetAllGuardrailsQuery(ctx context.Context) (*query.GetAllGuardrailsQuery, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &query.GetAllGuardrailsQuery{
		Ctx:          ctx,
		ExperimentID: id,
		Enabled:      req.Enabled,
	}, nil
}

type GetListGuardrailIncidents struct {
	SpecifiedRequest
	GuardrailSpecifiedRequest
	PaginationRequest
}

func (req *GetListGuardrailIncidents) ToGetGuardrailIncidents(ctx context.Context) (*query.GetGuardrailIncidentsQuery, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	guardrailID, err := uuid.Parse(req.GuardrailID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &query.GetGuardrailIncidentsQuery{
		Ctx:          ctx,
		ExperimentID: id,
		ID:           guardrailID,
		Page:         req.Page,
		Size:         req.Size,
	}, nil
}
