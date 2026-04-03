package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	command2 "backend/internal/application/command"
	"backend/internal/application/common"
	mapper "backend/internal/application/mappers"
	"backend/internal/application/query"
	"backend/internal/domain/entities"
	"backend/internal/domain/repositories"
	"backend/internal/infra/kafka"
	"backend/internal/infra/logger"
)

type EventService struct {
	clickhouseRepo  repositories.ClickhouseRepository
	cacheRepository repositories.CacheRepository
	eventRepo       repositories.EventRepository
	publisher       *kafka.EventPublisher
	logger          *logger.Logger
}

func NewEventService(publisher *kafka.EventPublisher, logger *logger.Logger, cacheRepository repositories.CacheRepository, eventRepo repositories.EventRepository, clickhouseRepository repositories.ClickhouseRepository) *EventService {
	return &EventService{
		clickhouseRepo:  clickhouseRepository,
		cacheRepository: cacheRepository,
		publisher:       publisher,
		logger:          logger,
		eventRepo:       eventRepo,
	}
}

func (s *EventService) ProcessEvent(eventCommand *command2.AcceptEventCommand) (*command2.AcceptBatchEventCommandResult, error) {
	lg := eventCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	//nolint:staticcheck
	ctx := context.WithValue(context.Background(), "logger", log)
	commandResult := &command2.AcceptBatchEventCommandResult{
		Errors: make(map[string]string),
	}
	ev, err := s.buildEvent(eventCommand.DecideID, eventCommand.EventType, eventCommand.Timestamp, eventCommand.Properties)
	if err != nil {
		log.Errorf("failed to build event: %v", err)
		commandResult.Errors[eventCommand.DecideID] = err.Error()
		return commandResult, nil
	}
	if err := s.ValidateEvent(ctx, ev); err != nil {
		log.Errorf("failed to validate event: %v", err)
		commandResult.Errors[eventCommand.DecideID] = fmt.Sprintf("validation failed: %v", err)
		return commandResult, nil
	}

	if err := s.publisher.Publish(ctx, ev); err != nil {
		log.Errorf("failed to publish event: %v", err)
		return nil, err
	}

	commandResult.Accepted = 1
	return commandResult, nil
}

func (s *EventService) ProcessBatchEvent(eventBatchCommand *command2.AcceptBatchEventCommand) (*command2.AcceptBatchEventCommandResult, error) {
	lg := eventBatchCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	//nolint:staticcheck
	ctx := context.WithValue(context.Background(), "logger", log)
	commandResult := &command2.AcceptBatchEventCommandResult{
		Errors: make(map[string]string),
	}
	for _, event := range eventBatchCommand.Events {
		ev, err := s.buildEvent(event.DecideID, event.EventType, event.Timestamp, event.Properties)
		if err != nil {
			log.Errorf("failed to build event: %v", err)
			commandResult.Errors[event.DecideID] = err.Error()
			continue
		}
		if err := s.ValidateEvent(ctx, ev); err != nil {
			log.Errorf("failed to validate event: %v", err)
			commandResult.Errors[event.DecideID] = fmt.Sprintf("validation failed: %v", err)
			continue
		}
		if err := s.publisher.Publish(ctx, ev); err != nil {
			log.Errorf("failed to publish event: %v", err)
			commandResult.Errors[event.DecideID] = err.Error()
			continue
		}
		commandResult.Accepted++
	}

	return commandResult, nil
}

func (s *EventService) CreateEventType(createEventTypeCommand *command2.CreateEventTypeCommand) (*command2.CreateEventTypeCommandResult, error) {
	lg := createEventTypeCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	eventType := entities.NewEventType(
		createEventTypeCommand.Key,
		createEventTypeCommand.Name,
		createEventTypeCommand.Description,
		createEventTypeCommand.RequiresExposure,
		createEventTypeCommand.RequiredProperties,
		createEventTypeCommand.ValidationRules,
	)
	err := s.eventRepo.CreateEventType(createEventTypeCommand.Ctx, eventType)
	if err != nil {
		log.Errorf("failed to create event: %v", err)
		return nil, err
	}
	result := &command2.CreateEventTypeCommandResult{
		Result: mapper.NewEventTypeResultFromEntity(eventType),
	}
	return result, nil
}

func (s *EventService) GetEventTypeByKey(getEventTypeByKey *query.GetEventTypeByKeyQuery) (*query.GetEventTypeByKeyQueryResult, error) {
	lg := getEventTypeByKey.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	event, err := s.eventRepo.GetEventTypeByKey(getEventTypeByKey.Ctx, getEventTypeByKey.Key)
	if err != nil {
		log.Errorf("failed to get event by key: %v", err)
		return nil, err
	}
	result := &query.GetEventTypeByKeyQueryResult{
		Result: mapper.NewEventTypeResultFromEntity(event),
	}
	return result, nil
}

func (s *EventService) GetListEventTypeQuery(getListEventTypeQuery *query.GetListEventTypeQuery) (*query.GetListEventTypeQueryResult, error) {
	lg := getListEventTypeQuery.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	events, err := s.eventRepo.GetListEventType(getListEventTypeQuery.Ctx, getListEventTypeQuery.IsArchived)
	if err != nil {
		log.Errorf("failed to get events: %v", err)
		return nil, err
	}
	res := make([]*common.EventTypeResult, 0, len(events))
	for _, event := range events {
		res = append(res, mapper.NewEventTypeResultFromEntity(event))
	}
	return &query.GetListEventTypeQueryResult{
		Result: res,
	}, nil
}

func (s *EventService) UpdateEventType(updateEventTypeCommand *command2.UpdateEventTypeCommand) (*command2.UpdateEventTypeCommandResult, error) {
	lg := updateEventTypeCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	eventType, err := s.eventRepo.GetEventTypeByKey(updateEventTypeCommand.Ctx, updateEventTypeCommand.Key)
	if err != nil {
		log.Errorf("failed to get event by key: %v", err)
		return nil, err
	}
	eventType.UpdateEventType(
		updateEventTypeCommand.Name,
		updateEventTypeCommand.Description,
		updateEventTypeCommand.RequiresExposure,
		updateEventTypeCommand.RequiredProperties,
		updateEventTypeCommand.ValidationRules,
	)

	err = s.eventRepo.UpdateEventType(updateEventTypeCommand.Ctx, eventType)
	if err != nil {
		log.Errorf("failed to update event: %v", err)
		return nil, err
	}
	result := &command2.UpdateEventTypeCommandResult{
		Result: mapper.NewEventTypeResultFromEntity(eventType),
	}
	return result, nil
}

func (s *EventService) ArchiveEventTypeByKey(archiveEventTypeByKey *command2.ArchiveEventTypeCommand) error {
	lg := archiveEventTypeByKey.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	err := s.eventRepo.DeleteEventType(archiveEventTypeByKey.Ctx, archiveEventTypeByKey.Key, time.Now())
	if err != nil {
		log.Errorf("failed to delete event by key: %v", err)
		return err
	}
	return nil
}

func (s *EventService) ValidateEvent(ctx context.Context, event *entities.Event) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	eventType, err := s.cacheRepository.GetEventType(ctx, string(event.EventType))
	if err != nil {
		log.Errorf("failed to get event by key: %v", err)
		return &entities.DomainError{
			Message: "Unknown event type: " + string(event.EventType),
			Err:     entities.ErrInvalidValue,
		}
	}

	if eventType.IsArchived {
		return &entities.DomainError{
			Message: "Event type is archived: " + string(event.EventType),
			Err:     entities.ErrInvalidValue,
		}
	}
	event.Name = eventType.Name
	event.ValidationRules = eventType.ValidationRules

	return eventType.ValidateProperties(event.Properties)
}

func (s *EventService) buildEvent(decideID, eventType string, timestamp time.Time, properties map[string]string) (*entities.Event, error) {
	parts := strings.Split(decideID, ":")
	if len(parts) != 3 {
		return nil, &entities.DomainError{
			Message: fmt.Sprintf("invalid decideID format: %s", decideID),
			Err:     entities.ErrInvalidValue,
		}
	}
	expID, err := uuid.Parse(parts[0])
	if err != nil {
		return nil, &entities.DomainError{
			Message: fmt.Sprintf("invalid experiment format: %s", decideID),
			Err:     entities.ErrInvalidValue,
		}
	}
	ev, err := entities.NewEvent(
		entities.EventType(eventType),
		decideID,
		"",
		expID,
		parts[1],
		parts[2],
		timestamp,
		properties)
	if err != nil {
		return nil, err
	}
	return ev, nil
}
