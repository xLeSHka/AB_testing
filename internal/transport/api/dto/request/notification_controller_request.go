package request

import (
	"context"
	"time"

	"github.com/google/uuid"

	"backend/internal/application/command"
	"backend/internal/domain/entities"
)

type AcceptNotificationRequest struct {
	ExperimentID   uuid.UUID              `json:"experiment_id"   validate:"omitempty"`
	UserID         uuid.UUID              `json:"user_id"         validate:"omitempty"`
	MetricID       uuid.UUID              `json:"metric_id"`
	ExperimentName string                 `json:"experiment_name" validate:"omitempty"`
	Event          string                 `json:"event"           validate:"omitempty"`
	Environment    string                 `json:"environment"     validate:"omitempty"`
	Severity       string                 `json:"severity"        validate:"omitempty"`
	Message        string                 `json:"message"         validate:"omitempty"`
	Details        map[string]interface{} `json:"details"`
	Timestamp      time.Time              `json:"timestamp"       validate:"omitempty"`
}

func (r *AcceptNotificationRequest) ToSendNotificationCommand(ctx context.Context) (*command.SendNotificationCommand, error) {
	event := entities.NotificationEvent(r.Event)
	if _, ok := entities.NotificationEvents[entities.NotificationEvent(r.Event)]; !ok {
		return nil, &entities.DomainError{
			Message: "unknown notification event: " + r.Event,
			Err:     entities.ErrInvalidValue,
		}
	}
	return &command.SendNotificationCommand{
		Ctx:            ctx,
		ExperimentID:   r.ExperimentID,
		UserID:         r.UserID,
		MetricID:       r.MetricID,
		ExperimentName: r.ExperimentName,
		Event:          event,
		Environment:    r.Environment,
		Severity:       r.Severity,
		Message:        r.Message,
		Details:        r.Details,
		Timestamp:      r.Timestamp,
	}, nil
}
