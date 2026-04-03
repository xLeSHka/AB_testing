package entities

import (
	"time"

	"github.com/google/uuid"
)

type RampPlanStatus string

const (
	RampPlanStatusActive    RampPlanStatus = "active"
	RampPlanStatusPaused    RampPlanStatus = "paused"
	RampPlanStatusCompleted RampPlanStatus = "completed"
	RampPlanStatusRollback  RampPlanStatus = "rollback"
	RampPlanStatusStepped   RampPlanStatus = "stepped"
	RampPlanStatusFailed    RampPlanStatus = "failed"
)

var RampPlanStatuses = map[RampPlanStatus]RampPlanStatus{
	RampPlanStatusActive:    RampPlanStatusActive,
	RampPlanStatusPaused:    RampPlanStatusPaused,
	RampPlanStatusCompleted: RampPlanStatusCompleted,
	RampPlanStatusRollback:  RampPlanStatusRollback,
	RampPlanStatusStepped:   RampPlanStatusStepped,
	RampPlanStatusFailed:    RampPlanStatusFailed,
}

type RampStage struct {
	TrafficPercent float64
	MinExposures   int64
	MinSeconds     int
	Gates          []float64
}
type RampSafetyAction struct {
	OnGuardrailFail GuardrailAction
	OnGateFail      GuardrailAction
	OnDQFail        GuardrailAction
}

type RampDataRequirements struct {
	MinExposuresTotal      int64
	MinExposuresPerVariant int64
	MinSecondsOnStage      int
}

type RampPlan struct {
	ExperimentID   uuid.UUID
	UserID         uuid.UUID
	Enabled        bool
	Status         RampPlanStatus
	Stages         []RampStage
	SafetyActions  RampSafetyAction
	MetricID       uuid.UUID
	DataReqs       RampDataRequirements
	CurrentStage   int
	StageStartedAt *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func NewRampPlan(experiment *Experiment, enabled bool, stages []RampStage, safetyActions RampSafetyAction, metricID, userID uuid.UUID, dataReqs RampDataRequirements) (*RampPlan, error) {
	if len(stages) == 0 {
		return nil, &DomainError{
			Message: "no stages defined",
			Err:     ErrInvalidValue,
		}
	}
	if experiment.AudiencePct != int(stages[0].TrafficPercent*10000) {
		return nil, &DomainError{
			Message: "first stage must match to current audience percentage",
			Err:     ErrInvalidValue,
		}
	}
	for i := 0; i < len(stages)-1; i++ {
		if stages[i+1].TrafficPercent <= stages[i].TrafficPercent {
			return nil, &DomainError{
				Message: "new traffic percentage must be greater than traffic percentage on previous stage",
				Err:     ErrInvalidValue,
			}
		}
	}
	var stageStartedAt *time.Time
	var status RampPlanStatus
	if enabled {
		temp := time.Now().UTC()
		stageStartedAt = &temp
		status = RampPlanStatusActive
	} else {
		status = RampPlanStatusPaused
	}
	return &RampPlan{
		ExperimentID:   experiment.ID,
		UserID:         userID,
		Enabled:        enabled,
		Stages:         stages,
		SafetyActions:  safetyActions,
		Status:         status,
		MetricID:       metricID,
		DataReqs:       dataReqs,
		CurrentStage:   0,
		StageStartedAt: stageStartedAt,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}, nil
}

func (rp *RampPlan) UpdateStage(targetStage int) error {
	if (len(rp.Stages) - 1) < targetStage-1 {
		return &DomainError{
			Message: "target stage not exists",
			Err:     ErrInvalidValue,
		}
	}
	if rp.Enabled {
		temp := time.Now().UTC()
		rp.StageStartedAt = &temp
	}
	rp.CurrentStage = targetStage
	rp.UpdatedAt = time.Now()
	return nil
}

func (rp *RampPlan) UpdateRampPlan(experiment *Experiment, enabled bool, status RampPlanStatus, stages []RampStage, safetyActions RampSafetyAction, metricID uuid.UUID, dataReqs RampDataRequirements) error {
	if len(stages) == 0 {
		return &DomainError{
			Message: "no stages defined",
			Err:     ErrInvalidValue,
		}
	}
	if experiment.AudiencePct != int(stages[0].TrafficPercent*10000) {
		return &DomainError{
			Message: "first stage must match to current audience percentage",
			Err:     ErrInvalidValue,
		}
	}
	for i := 0; i < len(stages)-1; i++ {
		if stages[i+1].TrafficPercent <= stages[i].TrafficPercent {
			return &DomainError{
				Message: "new traffic percentage must be greater than traffic percentage on previous stage",
				Err:     ErrInvalidValue,
			}
		}
	}
	var stageStartedAt *time.Time
	if enabled {
		if status != RampPlanStatusActive {
			return &DomainError{
				Message: "status must be active",
				Err:     ErrInvalidValue,
			}
		}
		temp := time.Now().UTC()
		stageStartedAt = &temp
	}
	rp.Enabled = enabled
	rp.Stages = stages
	rp.Status = status
	rp.SafetyActions = safetyActions
	rp.MetricID = metricID
	rp.DataReqs = dataReqs
	rp.CurrentStage = 0
	rp.StageStartedAt = stageStartedAt
	rp.UpdatedAt = time.Now()
	return nil
}

func (rp *RampPlan) UpdateEnabled(enabled bool, status RampPlanStatus) error {
	if rp.StageStartedAt == nil {
		if enabled && !rp.Enabled {
			temp := time.Now().UTC()
			rp.StageStartedAt = &temp
		}
	}
	if enabled {
		if status != RampPlanStatusActive {
			return &DomainError{
				Message: "status must be active",
				Err:     ErrInvalidValue,
			}
		}
	}
	rp.Enabled = enabled
	rp.Status = status
	rp.UpdatedAt = time.Now()
	return nil
}

type RampDecision struct {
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

func NewRampDecision(experimentID, metricID uuid.UUID, stageFrom int, stageTo *int, action, reason, decidedBy string, metricValue float64, manualOperator *uuid.UUID) *RampDecision {
	return &RampDecision{
		ID:             uuid.New(),
		ExperimentID:   experimentID,
		StageFrom:      stageFrom,
		StageTo:        stageTo,
		Action:         action,
		Reason:         reason,
		MetricID:       metricID,
		MetricValue:    metricValue,
		DecidedBy:      decidedBy,
		ManualOperator: manualOperator,
		DecidedAt:      time.Now(),
	}
}
