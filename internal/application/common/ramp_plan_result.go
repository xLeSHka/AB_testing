package common

import (
	"time"

	"github.com/google/uuid"

	"backend/internal/domain/entities"
)

type RampPlanResult struct {
	ExperimentID   uuid.UUID
	UserID         uuid.UUID
	Enabled        bool
	Status         entities.RampPlanStatus
	Stages         []entities.RampStage
	SafetyActions  entities.RampSafetyAction
	MetricID       uuid.UUID
	DataReqs       entities.RampDataRequirements
	CurrentStage   int
	StageStartedAt *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
type RampPlanDecisionResult struct {
	ID             uuid.UUID
	ExperimentID   uuid.UUID
	StageFrom      int
	StageTo        *int
	Action         string
	Reason         string
	MetricID       uuid.UUID
	MetricValue    float64
	DecidedBy      string
	ManualOperator *uuid.UUID
	DecidedAt      time.Time
}
