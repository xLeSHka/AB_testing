package entities

import (
	"time"

	"github.com/google/uuid"
)

type NotificationEvent string

const (
	EventExperimentCreated       NotificationEvent = "experiment.created"
	EventExperimentUpdated       NotificationEvent = "experiment.updated"
	EventExperimentUpdatedStatus NotificationEvent = "experiment.updated.status"
	EventExperimentReview        NotificationEvent = "experiment.review"
	EventMetricCreated           NotificationEvent = "metric.created"
	EventMetricUpdated           NotificationEvent = "metric.updated"
	EventMetricDeleted           NotificationEvent = "metric.deleted"

	EventGuardrailResolved NotificationEvent = "guardrail.resolved"

	EventAutopilotPaused   NotificationEvent = "autopilot.paused"
	EventAutopilotRollback NotificationEvent = "autopilot.rollback"
	EventAutopilotStepBack NotificationEvent = "autopilot.step_back"
	EventAutopilotAdvanced NotificationEvent = "autopilot.advanced"
	EventAutopilotFailed   NotificationEvent = "autopilot.failed"

	DQAlerts NotificationEvent = "data.quality.alerts"
)

var NotificationEvents = map[NotificationEvent]NotificationEvent{
	EventExperimentCreated:       EventExperimentCreated,
	EventExperimentUpdated:       EventExperimentUpdated,
	EventExperimentUpdatedStatus: EventExperimentUpdated,
	EventExperimentReview:        EventExperimentReview,
	EventMetricCreated:           EventMetricCreated,
	EventMetricUpdated:           EventMetricUpdated,
	EventMetricDeleted:           EventMetricDeleted,
	EventGuardrailResolved:       EventGuardrailResolved,
	EventAutopilotPaused:         EventAutopilotPaused,
	EventAutopilotRollback:       EventAutopilotRollback,
	EventAutopilotStepBack:       EventAutopilotStepBack,
	EventAutopilotAdvanced:       EventAutopilotAdvanced,
	EventAutopilotFailed:         EventAutopilotFailed,
	DQAlerts:                     DQAlerts,
}

type NotificationChannel string

const (
	ChannelTelegram NotificationChannel = "telegram"
	ChannelSlack    NotificationChannel = "slack"
	ChannelEmail    NotificationChannel = "email"
)

type NotificationRule struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Name        string
	Description string
	Enabled     bool
	Events      []NotificationEvent
	Filters     *NotificationFilters
	Recipients  []Recipient
	RateLimit   *RateLimit
	Priority    int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

var Events = map[NotificationEvent]NotificationEvent{
	EventExperimentCreated:       EventExperimentCreated,
	EventExperimentUpdated:       EventExperimentUpdated,
	EventExperimentUpdatedStatus: EventExperimentUpdatedStatus,
	EventExperimentReview:        EventExperimentReview,
	EventMetricCreated:           EventMetricCreated,
	EventMetricUpdated:           EventMetricUpdated,
	EventMetricDeleted:           EventMetricDeleted,
	EventAutopilotFailed:         EventAutopilotFailed,
	EventGuardrailResolved:       EventGuardrailResolved,
	DQAlerts:                     DQAlerts,
	EventAutopilotPaused:         EventAutopilotPaused,
	EventAutopilotRollback:       EventAutopilotRollback,
	EventAutopilotStepBack:       EventAutopilotStepBack,
	EventAutopilotAdvanced:       EventAutopilotAdvanced,
}

var Channels = map[NotificationChannel]NotificationChannel{
	ChannelTelegram: ChannelTelegram,
	ChannelSlack:    ChannelSlack,
	ChannelEmail:    ChannelEmail,
}

func NewNotificationRule(userID uuid.UUID, name, description string, enabled bool, events []NotificationEvent, filters *NotificationFilters, recipients []Recipient, rateLimit *RateLimit, priority int) *NotificationRule {
	return &NotificationRule{
		ID:          uuid.New(),
		UserID:      userID,
		Name:        name,
		Description: description,
		Enabled:     enabled,
		Events:      events,
		Filters:     filters,
		Recipients:  recipients,
		Priority:    priority,
		RateLimit:   rateLimit,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
}

func (nr *NotificationRule) Update(name, description string, enabled *bool, events []NotificationEvent, filters *NotificationFilters, recipients []Recipient, rateLimit *RateLimit, priority *int) {
	if name != "" {
		nr.Name = name
	}
	if description != "" {
		nr.Description = description
	}
	if enabled != nil {
		nr.Enabled = *enabled
	}
	if events != nil {
		nr.Events = events
	}
	if filters != nil {
		if filters.Severity != nil {
			nr.Filters.Severity = filters.Severity
		}
		if filters.Metrics != nil {
			nr.Filters.Metrics = filters.Metrics
		}
		if filters.Environment != nil {
			nr.Filters.Environment = filters.Environment
		}
		if filters.ExperimentIDs != nil {
			nr.Filters.ExperimentIDs = filters.ExperimentIDs
		}
	}
	if recipients != nil {
		nr.Recipients = recipients
	}
	if rateLimit != nil {
		nr.RateLimit = rateLimit
	}
	if priority != nil {
		nr.Priority = *priority
	}
	nr.UpdatedAt = time.Now()
}

type NotificationFilters struct {
	ExperimentIDs []uuid.UUID
	Severity      []string
	Environment   []string
	Metrics       []uuid.UUID
}

type Recipient struct {
	Type       NotificationChannel
	Identifier string
}

type RateLimit struct {
	MaxNotifications int
	WindowSeconds    int
}

type Notification struct {
	ID        uuid.UUID
	RuleID    uuid.UUID
	Event     NotificationEvent
	Recipient Recipient
	Subject   string
	Message   string
	Priority  int
	Error     string
	Metadata  map[string]interface{}
}
