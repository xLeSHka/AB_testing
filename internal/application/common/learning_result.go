package common

import (
	"time"

	"github.com/google/uuid"

	"backend/internal/domain/entities"
)

type LearningResult struct {
	ID             uuid.UUID
	ExperimentID   uuid.UUID
	Hypothesis     string
	MetricID       uuid.UUID
	Result         entities.LearningResult
	Action         entities.LearningAction
	Outcome        string
	Reason         string
	Insights       string
	FlagKey        string
	LayerID        string
	Target         string
	GuardrailsUsed []string
	MetricTypes    []string
	CreatedBy      uuid.UUID
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
type LearningVersionResult struct {
	ID           uuid.UUID
	ExperimentID uuid.UUID
	ChangeReason string
	ChangedBy    uuid.UUID
	ChangedAt    time.Time
	Snapshot     interface{}
}
