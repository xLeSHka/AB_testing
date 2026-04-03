package mappers

import (
	"backend/internal/application/common"
	"backend/internal/domain/entities"
)

func NewEventTypeResultFromEntity(eventType *entities.Event) *common.EventTypeResult {
	return &common.EventTypeResult{
		Key:                eventType.Key,
		Name:               eventType.Name,
		Description:        eventType.Description,
		RequiresExposure:   eventType.RequiresExposure,
		RequiredProperties: eventType.RequiredProperties,
		ValidationRules:    eventType.ValidationRules,
		CreatedAt:          eventType.CreatedAt,
		UpdatedAt:          eventType.UpdatedAt,
	}
}
