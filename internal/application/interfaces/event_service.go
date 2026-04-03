package interfaces

import (
	"context"

	command2 "backend/internal/application/command"
	"backend/internal/application/query"
	"backend/internal/domain/entities"
)

type EventService interface {
	ProcessEvent(eventCommand *command2.AcceptEventCommand) (*command2.AcceptBatchEventCommandResult, error)
	ProcessBatchEvent(eventBatchCommand *command2.AcceptBatchEventCommand) (*command2.AcceptBatchEventCommandResult, error)
	CreateEventType(createEventTypeCommand *command2.CreateEventTypeCommand) (*command2.CreateEventTypeCommandResult, error)
	GetEventTypeByKey(getEventTypeByKey *query.GetEventTypeByKeyQuery) (*query.GetEventTypeByKeyQueryResult, error)
	GetListEventTypeQuery(query *query.GetListEventTypeQuery) (*query.GetListEventTypeQueryResult, error)
	UpdateEventType(updateEventTypeCommand *command2.UpdateEventTypeCommand) (*command2.UpdateEventTypeCommandResult, error)
	ArchiveEventTypeByKey(archiveEventTypeByKey *command2.ArchiveEventTypeCommand) error
	ValidateEvent(ctx context.Context, event *entities.Event) error
}
