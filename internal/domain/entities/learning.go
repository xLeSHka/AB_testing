package entities

import (
	"time"

	"github.com/google/uuid"
)

type LearningResult string

const (
	LearningResultWinner      LearningResult = "winner"
	LearningResultNoEffect    LearningResult = "no_effect"
	LearningResultDegradation LearningResult = "degradation"
)

var LearningResults = map[LearningResult]LearningResult{
	LearningResultWinner:      LearningResultWinner,
	LearningResultNoEffect:    LearningResultNoEffect,
	LearningResultDegradation: LearningResultDegradation,
}

type LearningAction string

const (
	LearningActionRollout  LearningAction = "rollout"
	LearningActionRollback LearningAction = "rollback"
	LearningActionIterate  LearningAction = "iterate"
	LearningActionContinue LearningAction = "continue"
)

var LearningActions = map[LearningAction]LearningAction{
	LearningActionRollout:  LearningActionRollout,
	LearningActionRollback: LearningActionRollback,
	LearningActionIterate:  LearningActionIterate,
	LearningActionContinue: LearningActionContinue,
}

type LearningVersion struct {
	ID           uuid.UUID
	ExperimentID uuid.UUID

	ChangeReason string
	Snapshot     interface{}
	CreatedBy    uuid.UUID
	CreatedAt    time.Time
}

func NewLearningVersion(
	ExperimentID, createdBy uuid.UUID, changeReason string, snapshot interface{},
) *LearningVersion {
	return &LearningVersion{
		ID:           uuid.New(),
		ExperimentID: ExperimentID,
		ChangeReason: changeReason,
		CreatedBy:    createdBy,
		Snapshot:     snapshot,
		CreatedAt:    time.Now(),
	}
}

type ExperimentLearning struct {
	ExperimentID uuid.UUID
	Reason       string
	Hypothesis   string
	MetricID     uuid.UUID
	Result       LearningResult
	Action       LearningAction
	Outcome      string
	Insights     string

	FlagKey        string
	LayerID        string
	Target         string
	GuardrailsUsed []string
	MetricTypes    []string
	CreatedBy      uuid.UUID
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func NewLearning(
	experimentID, metricID uuid.UUID, result LearningResult,
	action LearningAction, hypothesis, outcome, insight, flagKey, target, layerID, reason string,
	createdBy uuid.UUID,
) *ExperimentLearning {
	return &ExperimentLearning{
		ExperimentID: experimentID,
		Hypothesis:   hypothesis,
		MetricID:     metricID,
		Result:       result,
		Action:       action,
		Outcome:      outcome,
		Insights:     insight,
		FlagKey:      flagKey,
		LayerID:      layerID,
		Reason:       reason,
		Target:       target,
		CreatedBy:    createdBy,
		UpdatedAt:    time.Now(),
		CreatedAt:    time.Now(),
	}
}

func (l *ExperimentLearning) Update(metricID uuid.UUID, result LearningResult,
	action LearningAction, hypothesis, outcome, insight, target, layerID, reason string,
	createdBy uuid.UUID,
) {
	l.MetricID = metricID
	l.Result = result
	l.Hypothesis = hypothesis
	l.Action = action
	l.Outcome = outcome
	l.Insights = insight
	l.Target = target
	l.Reason = reason
	l.LayerID = layerID
	l.CreatedBy = createdBy
	l.UpdatedAt = time.Now()
}
