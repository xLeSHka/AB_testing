package common

import (
	"time"

	"github.com/google/uuid"

	"backend/internal/domain/entities"
)

type NotificationRuleResult struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Name        string
	Description string
	Enabled     bool
	Events      []entities.NotificationEvent
	Filters     entities.NotificationFilters
	Recipients  []entities.Recipient
	RateLimit   *entities.RateLimit
	Priority    int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
