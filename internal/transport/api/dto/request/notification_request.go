package request

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"backend/internal/application/command"
	"backend/internal/application/query"
	"backend/internal/domain/entities"
)

type NotificationSpecifiedRequest struct {
	NotificationID string `json:"-" param:"notificationId" mod:"trim" validate:"required"`
}
type CreateNotificationRequest struct {
	Name        string              `json:"name" mod:"trim" validate:"required,gte=2,lte=255"`
	Description string              `json:"description" mod:"trim" validate:"omitempty,lte=500"`
	Enabled     *bool               `json:"enabled" mod:"trim" validate:"required"`
	Events      []string            `json:"events" validate:"required,gte=1"`
	Filters     NotificationFilters `json:"filters" validate:"required"`
	Recipients  []Recipient         `json:"recipients" validate:"required,gte=1,dive"`
	RateLimit   RateLimit           `json:"rate_limit" validate:"required"`
	Priority    int                 `json:"priority" validate:"required,gte=1,lte=10"`
}
type NotificationFilters struct {
	ExperimentIDs []string `json:"experiment_ids" mod:"trim" validate:"omitempty,gte=1"`
	Severity      []string `json:"severity" mod:"trim" validate:"omitempty,gte=1"`
	Environment   []string `json:"environment" mod:"trim" validate:"omitempty,gte=1"`
	Metrics       []string `json:"metrics" mod:"trim" validate:"omitempty,gte=1"`
}
type Recipient struct {
	Type       string `json:"type" mod:"trim" validate:"required"`
	Identifier string `json:"identifier" mod:"trim" validate:"required"`
}
type RateLimit struct {
	MaxNotifications int `json:"max_notifications" validate:"required,gte=1"`
	WindowSeconds    int `json:"window_seconds" validate:"required,gte=1"`
}

func (req *CreateNotificationRequest) ToCreateNotificationCommand(userID uuid.UUID, ctx context.Context) (*command.CreateRuleCommand, error) {
	events := make([]entities.NotificationEvent, 0, len(req.Events))
	for _, event := range req.Events {
		ev, ok := entities.Events[entities.NotificationEvent(event)]
		if !ok {
			return nil, &entities.DomainError{
				Message: fmt.Sprintf("invalid event %s", event),
				Err:     entities.ErrInvalidValue,
			}
		}
		events = append(events, ev)
	}
	filters := &entities.NotificationFilters{
		ExperimentIDs: nil,
		Severity:      req.Filters.Severity,
		Environment:   req.Filters.Environment,
		Metrics:       nil,
	}
	if req.Filters.ExperimentIDs != nil {
		filters.ExperimentIDs = make([]uuid.UUID, 0, len(req.Filters.ExperimentIDs))
		for _, id := range req.Filters.ExperimentIDs {
			expID, err := uuid.Parse(id)
			if err != nil {
				return nil, &entities.DomainError{
					Message: fmt.Sprintf("invalid experimentID %s", id),
					Err:     entities.ErrInvalidValue,
				}
			}
			filters.ExperimentIDs = append(filters.ExperimentIDs, expID)
		}
	}
	if req.Filters.Metrics != nil {
		filters.Metrics = make([]uuid.UUID, 0, len(req.Filters.Metrics))
		for _, id := range req.Filters.Metrics {
			metricID, err := uuid.Parse(id)
			if err != nil {
				return nil, &entities.DomainError{
					Message: fmt.Sprintf("invalid metricID %s", id),
					Err:     entities.ErrInvalidValue,
				}
			}
			filters.Metrics = append(filters.Metrics, metricID)
		}
	}
	recipients := make([]entities.Recipient, 0, len(req.Recipients))
	for _, recipient := range req.Recipients {
		ch, ok := entities.Channels[entities.NotificationChannel(recipient.Type)]
		if !ok {
			return nil, &entities.DomainError{
				Message: fmt.Sprintf("invalid channel %s", recipient.Type),
				Err:     entities.ErrInvalidValue,
			}
		}
		recipients = append(recipients, entities.Recipient{
			Identifier: recipient.Identifier,
			Type:       ch,
		})
	}

	return &command.CreateRuleCommand{
		Ctx:         ctx,
		UserID:      userID,
		Name:        req.Name,
		Description: req.Description,
		Enabled:     *req.Enabled,
		Events:      events,
		Filters:     filters,
		Priority:    req.Priority,
		Recipients:  recipients,
		RateLimit: &entities.RateLimit{
			MaxNotifications: req.RateLimit.MaxNotifications,
			WindowSeconds:    req.RateLimit.WindowSeconds,
		},
	}, nil
}

type GetNotificationByIDRequest struct {
	NotificationSpecifiedRequest
}

func (req *GetNotificationByIDRequest) ToGetNotificationByIDQuery(userID uuid.UUID, ctx context.Context) (*query.GetRuleByIDQuery, error) {
	notificationID, err := uuid.Parse(req.NotificationID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &query.GetRuleByIDQuery{
		Ctx:    ctx,
		ID:     notificationID,
		UserID: userID,
	}, nil
}

type UpdateNotificationRequest struct {
	NotificationSpecifiedRequest
	Name        string               `json:"name" mod:"trim" validate:"omitempty,gte=2,lte=255"`
	Description string               `json:"description" mod:"trim" validate:"omitempty,lte=500"`
	Enabled     *bool                `json:"enabled" validate:"omitempty"`
	Events      []string             `json:"events" validate:"omitempty,gte=1"`
	Filters     *NotificationFilters `json:"filters" validate:"omitempty,dive"`
	Recipients  []Recipient          `json:"recipients" validate:"omitempty,gte=1,dive"`
	RateLimit   *RateLimit           `json:"rate_limit" validate:"omitempty,dive"`
	Priority    *int                 `json:"priority" validate:"omitempty,gte=1,lte=10"`
}

func (req *UpdateNotificationRequest) ToUpdateNotificationCommand(userID uuid.UUID, ctx context.Context) (*command.UpdateNotificationRuleCommand, error) {
	notificationID, err := uuid.Parse(req.NotificationID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	var events []entities.NotificationEvent
	if req.Events != nil {
		events = make([]entities.NotificationEvent, 0, len(req.Events))
		for _, event := range req.Events {
			ev, ok := entities.Events[entities.NotificationEvent(event)]
			if !ok {
				return nil, &entities.DomainError{
					Message: fmt.Sprintf("invalid event %s", event),
					Err:     entities.ErrInvalidValue,
				}
			}
			events = append(events, ev)
		}
	}
	var filters *entities.NotificationFilters
	if req.Filters != nil {
		filters = &entities.NotificationFilters{
			ExperimentIDs: nil,
			Severity:      req.Filters.Severity,
			Environment:   req.Filters.Environment,
			Metrics:       nil,
		}
		if req.Filters.ExperimentIDs != nil {
			filters.ExperimentIDs = make([]uuid.UUID, 0, len(req.Filters.ExperimentIDs))
			for _, id := range req.Filters.ExperimentIDs {
				expID, err := uuid.Parse(id)
				if err != nil {
					return nil, &entities.DomainError{
						Message: fmt.Sprintf("invalid experimentID %s", id),
						Err:     entities.ErrInvalidValue,
					}
				}
				filters.ExperimentIDs = append(filters.ExperimentIDs, expID)
			}
		}
		if req.Filters.Metrics != nil {
			filters.Metrics = make([]uuid.UUID, 0, len(req.Filters.Metrics))
			for _, id := range req.Filters.Metrics {
				metricID, err := uuid.Parse(id)
				if err != nil {
					return nil, &entities.DomainError{
						Message: fmt.Sprintf("invalid metricID %s", id),
						Err:     entities.ErrInvalidValue,
					}
				}
				filters.Metrics = append(filters.Metrics, metricID)
			}
		}

	}
	var recipients []entities.Recipient
	if req.Recipients != nil {
		recipients = make([]entities.Recipient, 0, len(req.Recipients))
		for _, recipient := range req.Recipients {
			ch, ok := entities.Channels[entities.NotificationChannel(recipient.Type)]
			if !ok {
				return nil, &entities.DomainError{
					Message: fmt.Sprintf("invalid channel %s", recipient.Type),
					Err:     entities.ErrInvalidValue,
				}
			}
			recipients = append(recipients, entities.Recipient{
				Identifier: recipient.Identifier,
				Type:       ch,
			})
		}
	}
	var rateLimit *entities.RateLimit
	if req.RateLimit != nil {
		rateLimit = &entities.RateLimit{
			MaxNotifications: req.RateLimit.MaxNotifications,
			WindowSeconds:    req.RateLimit.WindowSeconds,
		}
	}
	return &command.UpdateNotificationRuleCommand{
		Ctx:         ctx,
		ID:          notificationID,
		UserID:      userID,
		Name:        req.Name,
		Description: req.Description,
		Enabled:     req.Enabled,
		Events:      events,
		Filters:     filters,
		Priority:    req.Priority,
		Recipients:  recipients,
		RateLimit:   rateLimit,
	}, nil
}

type DeleteNotificationRequest struct {
	NotificationSpecifiedRequest
}

func (req *DeleteNotificationRequest) ToDeleteNotificationCommand(userID uuid.UUID, ctx context.Context) (*command.DeleteNotificationRuleCommand, error) {
	guardrailID, err := uuid.Parse(req.NotificationID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &command.DeleteNotificationRuleCommand{
		Ctx:    ctx,
		UserID: userID,
		ID:     guardrailID,
	}, nil
}

type GetListNotificationsRequest struct {
	Enabled      *bool  `json:"-" query:"enabled" validate:"omitempty"`
	Event        string `json:"-" query:"event" validate:"omitempty"`
	ExperimentID string `json:"-" query:"experimentId" validate:"omitempty"`
	Severity     string `json:"-" query:"severity" validate:"omitempty"`
	MetricID     string `json:"-" query:"metricId" validate:"omitempty"`
	Environment  string `json:"-" query:"environment" validate:"omitempty"`
}

func (req *GetListNotificationsRequest) ToGetAllNotificationsQuery(userID uuid.UUID, ctx context.Context) (*query.GetAllRulesQuery, error) {
	expID := uuid.Nil
	var err error
	if req.ExperimentID != "" {
		expID, err = uuid.Parse(req.ExperimentID)
		if err != nil {
			return nil, &entities.DomainError{
				Message: "invalid experiment ID",
				Err:     entities.ErrInvalidValue,
			}
		}
	}
	metricID := uuid.Nil
	if req.MetricID != "" {
		metricID, err = uuid.Parse(req.MetricID)
		if err != nil {
			return nil, &entities.DomainError{
				Message: "invalid metric ID",
				Err:     entities.ErrInvalidValue,
			}
		}
	}
	var event entities.NotificationEvent
	if req.Event != "" {
		var ok bool
		event, ok = entities.Events[entities.NotificationEvent(req.Event)]
		if !ok {
			return nil, &entities.DomainError{
				Message: "invalid event",
				Err:     entities.ErrInvalidValue,
			}
		}
	}
	return &query.GetAllRulesQuery{
		Ctx:          ctx,
		ExperimentID: expID,
		MetricID:     metricID,
		Event:        event,
		Enabled:      req.Enabled,
		Severity:     req.Severity,
		Environment:  req.Environment,
		UserID:       userID,
	}, nil
}
