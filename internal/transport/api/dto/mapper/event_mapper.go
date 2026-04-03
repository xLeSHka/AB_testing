package mapper

import (
	command2 "backend/internal/application/command"
	"backend/internal/application/common"
	"backend/internal/transport/api/dto/response"
)

func ToBatchEventResponse(events *command2.AcceptBatchEventCommandResult) response.EventResponse {
	return response.EventResponse{
		Accepted:   events.Accepted,
		Duplicates: events.Duplicates,
		Errors:     events.Errors,
	}
}

func ToEventTypeResponse(eventType *common.EventTypeResult) response.EventTypeResponse {
	return response.EventTypeResponse{
		Key:                eventType.Key,
		Name:               eventType.Name,
		Description:        eventType.Description,
		RequiresExposure:   eventType.RequiresExposure,
		RequiredProperties: eventType.RequiredProperties,
		ValidationRules:    eventType.ValidationRules,
		IsArchived:         eventType.IsArchived,
		CreatedAt:          eventType.CreatedAt,
		UpdatedAt:          eventType.UpdatedAt,
	}
}
