package common

import (
	"time"

	"github.com/google/uuid"

	"backend/internal/domain/entities"
)

type GuardrailResult struct {
	ID            uuid.UUID
	ExperimentID  uuid.UUID
	MetricID      uuid.UUID
	Enabled       bool
	UserID        uuid.UUID
	Metric        *entities.Metric
	Direction     entities.GuardrailDirection
	Threshold     float64
	WindowSeconds int
	Action        entities.GuardrailAction
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
type GuardrailIncidentResult struct {
	ID            uuid.UUID
	ExperimentID  uuid.UUID
	GuardrailID   uuid.UUID
	Direction     entities.GuardrailDirection
	MetricID      uuid.UUID
	TriggeredAt   time.Time
	MetricValue   float64
	Threshold     float64
	Action        entities.GuardrailAction
	WindowSeconds int
	VariantName   string
}
