package repositories

import (
	"context"
	"time"

	"backend/internal/domain/entities"
)

type EventRepository interface {
	CreateEventType(ctx context.Context, event *entities.Event) error
	GetEventTypeByKey(ctx context.Context, key string) (*entities.Event, error)
	GetListEventType(ctx context.Context, isArchived *bool) ([]*entities.Event, error)
	UpdateEventType(ctx context.Context, event *entities.Event) error
	DeleteEventType(ctx context.Context, key string, updatedAt time.Time) error
}
