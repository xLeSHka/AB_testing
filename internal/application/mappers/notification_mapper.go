package mappers

import (
	"backend/internal/application/common"
	"backend/internal/domain/entities"
)

func NewNotificationRuleFromEntity(entity *entities.NotificationRule) *common.NotificationRuleResult {
	var filters entities.NotificationFilters
	if entity.Filters != nil {
		filters = *entity.Filters
	}
	return &common.NotificationRuleResult{
		ID:          entity.ID,
		Name:        entity.Name,
		Description: entity.Description,
		Enabled:     entity.Enabled,
		Events:      entity.Events,
		UserID:      entity.UserID,
		Recipients:  entity.Recipients,
		Filters:     filters,
		RateLimit:   entity.RateLimit,
		Priority:    entity.Priority,
		CreatedAt:   entity.CreatedAt,
		UpdatedAt:   entity.UpdatedAt,
	}
}
