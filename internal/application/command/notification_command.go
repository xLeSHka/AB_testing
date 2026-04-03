package command

import (
	"context"
	"time"

	"github.com/google/uuid"

	"backend/internal/application/common"
	"backend/internal/domain/entities"
)

type CreateRuleCommand struct {
	Ctx         context.Context
	UserID      uuid.UUID
	Name        string
	Description string
	Enabled     bool
	Events      []entities.NotificationEvent
	Filters     *entities.NotificationFilters
	Recipients  []entities.Recipient
	RateLimit   *entities.RateLimit
	Priority    int
}
type CreateRuleCommandResult struct {
	Result *common.NotificationRuleResult
}
type UpdateNotificationRuleCommand struct {
	Ctx         context.Context
	ID          uuid.UUID
	UserID      uuid.UUID
	Name        string
	Description string
	Enabled     *bool
	Events      []entities.NotificationEvent
	Filters     *entities.NotificationFilters
	Recipients  []entities.Recipient
	RateLimit   *entities.RateLimit
	Priority    *int
}
type UpdateNotificationRuleCommandResult struct {
	Result *common.NotificationRuleResult
}
type DeleteNotificationRuleCommand struct {
	Ctx    context.Context
	ID     uuid.UUID
	UserID uuid.UUID
}
type SendNotificationCommand struct {
	Ctx            context.Context
	ExperimentID   uuid.UUID
	UserID         uuid.UUID
	MetricID       uuid.UUID
	ExperimentName string
	Event          entities.NotificationEvent
	Environment    string
	Severity       string
	Message        string
	Details        map[string]interface{}
	Timestamp      time.Time
}
