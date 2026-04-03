package repositories

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/domain/entities"
)

type NotificationRepository interface {
	CreateRule(ctx context.Context, rule *entities.NotificationRule) error
	GetRuleByID(ctx context.Context, id, userID uuid.UUID) (*entities.NotificationRule, error)
	GetRules(ctx context.Context, enabled *bool, Event entities.NotificationEvent, ExperimentID uuid.UUID, Severity string, MetricID uuid.UUID, Environment string) ([]*entities.NotificationRule, error)
	UpdateRule(ctx context.Context, rule *entities.NotificationRule) error
	DeleteRule(ctx context.Context, id, userID uuid.UUID) error
}
