package request

import (
	"context"
	"time"

	"backend/internal/application/command"
	"backend/internal/application/query"
)

type AcceptEventRequest struct {
	EventType  string            `json:"event_type" mod:"trim" validate:"required"`
	DecideID   string            `json:"decide_id" mod:"trim" validate:"required"`
	Timestamp  time.Time         `json:"timestamp" mod:"trim" validate:"required"`
	Properties map[string]string `json:"properties" mod:"trim" validate:"omitempty,gte=1"`
}

func (r *AcceptEventRequest) ToAcceptEventCommand(ctx context.Context) (*command.AcceptEventCommand, error) {
	return &command.AcceptEventCommand{
		Ctx:        ctx,
		EventType:  r.EventType,
		DecideID:   r.DecideID,
		Timestamp:  r.Timestamp,
		Properties: r.Properties,
	}, nil
}

type AcceptBatchEventRequest struct {
	Events []AcceptEventRequest `json:"events"`
}

func (r *AcceptBatchEventRequest) ToAcceptBatchEventCommand(ctx context.Context) (*command.AcceptBatchEventCommand, error) {
	events := make([]*command.AcceptEventCommand, len(r.Events))
	for i, event := range r.Events {
		events[i] = &command.AcceptEventCommand{
			EventType:  event.EventType,
			DecideID:   event.DecideID,
			Timestamp:  event.Timestamp,
			Properties: event.Properties,
		}
	}
	return &command.AcceptBatchEventCommand{
		Ctx:    ctx,
		Events: events,
	}, nil
}

type CreateEventTypeRequest struct {
	Key                string            `json:"key" mod:"trim" validate:"required,gte=5,lte=255"`
	Name               string            `json:"name" mod:"trim" validate:"required,gte=5,lte=255"`
	Description        string            `json:"description,omitempty" mod:"trim" validate:"required,gte=5"`
	RequiresExposure   *bool             `json:"requires_exposure" validate:"required"`
	RequiredProperties []string          `json:"required_properties" validate:"required,gte=1"`
	ValidationRules    map[string]string `json:"validation_rules" validate:"required,gte=1"`
}

func (r *CreateEventTypeRequest) ToCreateEventTypeCommand(ctx context.Context) *command.CreateEventTypeCommand {
	return &command.CreateEventTypeCommand{
		Ctx:                ctx,
		Key:                r.Key,
		Name:               r.Name,
		Description:        r.Description,
		RequiresExposure:   *r.RequiresExposure,
		RequiredProperties: r.RequiredProperties,
		ValidationRules:    r.ValidationRules,
	}
}

type GetEventTypeByKeyRequest struct {
	Key string `json:"-" param:"key" mod:"trim" validate:"required,gte=5"`
}

func (r *GetEventTypeByKeyRequest) ToGetEventTypeByKeyQuery(ctx context.Context) *query.GetEventTypeByKeyQuery {
	return &query.GetEventTypeByKeyQuery{
		Ctx: ctx,
		Key: r.Key,
	}
}

type GetListEventType struct {
	IsArchived *bool `query:"isArchived" mod:"trim" validate:"omitempty"`
}

func (r *GetListEventType) ToGetListEventTypeQuery(ctx context.Context) *query.GetListEventTypeQuery {
	return &query.GetListEventTypeQuery{
		Ctx:        ctx,
		IsArchived: r.IsArchived,
	}
}

type UpdateEventTypeRequest struct {
	GetEventTypeByKeyRequest
	Name               string            `json:"name" mod:"trim" validate:"required,gte=5"`
	Description        string            `json:"description,omitempty" mod:"trim" validate:"required,gte=5"`
	RequiresExposure   *bool             `json:"requires_exposure" validate:"required"`
	RequiredProperties []string          `json:"required_properties" validate:"required,gte=1"`
	ValidationRules    map[string]string `json:"validation_rules" validate:"required,gte=1"`
}

func (r *UpdateEventTypeRequest) ToUpdateEventTypeCommand(ctx context.Context) *command.UpdateEventTypeCommand {
	return &command.UpdateEventTypeCommand{
		Ctx:                ctx,
		Key:                r.Key,
		Name:               r.Name,
		Description:        r.Description,
		RequiresExposure:   *r.RequiresExposure,
		RequiredProperties: r.RequiredProperties,
		ValidationRules:    r.ValidationRules,
	}
}

type DeleteEventTypeByKeyRequest struct {
	GetEventTypeByKeyRequest
}

func (r *DeleteEventTypeByKeyRequest) ToDeleteEventTypeByKeyCommand(ctx context.Context) *command.ArchiveEventTypeCommand {
	return &command.ArchiveEventTypeCommand{
		Ctx: ctx,
		Key: r.Key,
	}
}
