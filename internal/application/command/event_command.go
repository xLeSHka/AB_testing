package command

import (
	"context"
	"time"

	"backend/internal/application/common"
)

type AcceptEventCommand struct {
	Ctx        context.Context
	EventType  string
	DecideID   string
	Timestamp  time.Time
	Properties map[string]string
}
type AcceptBatchEventCommand struct {
	Ctx    context.Context
	Events []*AcceptEventCommand
}
type AcceptBatchEventCommandResult struct {
	Accepted   int
	Duplicates int
	Errors     map[string]string
}
type CreateEventTypeCommand struct {
	Ctx                context.Context
	Key                string
	Name               string
	Description        string
	RequiresExposure   bool
	RequiredProperties []string
	ValidationRules    map[string]string
}
type CreateEventTypeCommandResult struct {
	Result *common.EventTypeResult
}
type UpdateEventTypeCommand struct {
	Ctx                context.Context
	Key                string
	Name               string
	Description        string
	RequiresExposure   bool
	RequiredProperties []string
	ValidationRules    map[string]string
}
type UpdateEventTypeCommandResult struct {
	Result *common.EventTypeResult
}
type ArchiveEventTypeCommand struct {
	Ctx context.Context
	Key string
}
