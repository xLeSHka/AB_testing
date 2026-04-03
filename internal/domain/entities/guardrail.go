package entities

import (
	"time"

	"github.com/google/uuid"
)

type GuardrailAction string

const (
	Rollback GuardrailAction = "rollback"
	StepBack GuardrailAction = "step-back"
	Pause    GuardrailAction = "pause"
)

type GuardrailDirection string

const (
	GuardrailDirectionAbove GuardrailDirection = "above"
	GuardrailDirectionBelow GuardrailDirection = "below"
)

var Directions = map[GuardrailDirection]GuardrailDirection{
	GuardrailDirectionAbove: GuardrailDirectionAbove,
	GuardrailDirectionBelow: GuardrailDirectionBelow,
}

var GuardrailActions = map[GuardrailAction]GuardrailAction{
	Rollback: Rollback,
	StepBack: StepBack,
	Pause:    Pause,
}

type Guardrail struct {
	ID            uuid.UUID
	Direction     GuardrailDirection
	Enabled       bool
	ExperimentID  uuid.UUID
	MetricID      uuid.UUID
	UserID        uuid.UUID
	Metric        *Metric
	Threshold     float64
	WindowSeconds int
	Action        GuardrailAction
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func NewGuardrail(experimentID, metricID, userID uuid.UUID, direction GuardrailDirection, threshold float64, windowSeconds int, action GuardrailAction, enabled bool) *Guardrail {
	return &Guardrail{
		ID:            uuid.New(),
		ExperimentID:  experimentID,
		Direction:     direction,
		MetricID:      metricID,
		UserID:        userID,
		Threshold:     threshold,
		Enabled:       enabled,
		WindowSeconds: windowSeconds,
		Action:        action,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
}

func (g *Guardrail) Update(metricID uuid.UUID, direction GuardrailDirection, threshold float64, windowSeconds int, action GuardrailAction, enabled bool) {
	g.MetricID = metricID
	g.Enabled = enabled
	g.Direction = direction
	g.Threshold = threshold
	g.WindowSeconds = windowSeconds
	g.Action = action
	g.UpdatedAt = time.Now()
}

type GuardrailIncident struct {
	ID            uuid.UUID
	ExperimentID  uuid.UUID
	GuardrailID   uuid.UUID
	Direction     GuardrailDirection
	MetricID      uuid.UUID
	TriggeredAt   time.Time
	MetricValue   float64
	Threshold     float64
	Action        GuardrailAction
	WindowSeconds int
	VariantName   string
}
