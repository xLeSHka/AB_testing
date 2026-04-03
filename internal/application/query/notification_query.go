package query

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/application/common"
	"backend/internal/domain/entities"
)

type GetRuleByIDQuery struct {
	Ctx    context.Context
	ID     uuid.UUID
	UserID uuid.UUID
}
type GetRuleByIDQueryResult struct {
	Result *common.NotificationRuleResult
}
type GetAllRulesQuery struct {
	Ctx          context.Context
	Enabled      *bool
	UserID       uuid.UUID
	Event        entities.NotificationEvent
	ExperimentID uuid.UUID
	Severity     string
	MetricID     uuid.UUID
	Environment  string
}
type GetAllRulesQueryResult struct {
	Result []*common.NotificationRuleResult
}
