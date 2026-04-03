package response

import (
	"time"
)

type RampPlanResponse struct {
	ExperimentID   string               `json:"experiment_id"`
	Enabled        bool                 `json:"enabled"`
	Status         string               `json:"status"`
	Stages         []RampStage          `json:"stages"`
	SafetyActions  RampSafetyAction     `json:"safety_actions"`
	MetricID       string               `json:"metric_id"`
	DataReqs       RampDataRequirements `json:"data_reqs"`
	CurrentStage   int                  `json:"current_stage"`
	StageStartedAt *time.Time           `json:"stage_started_at,omitempty"`
	CreatedAt      time.Time            `json:"created_at"`
	UpdatedAt      time.Time            `json:"updated_at"`
}
type RampStage struct {
	TrafficPercent float64   `json:"traffic_percent" validate:"required,gt=0"`
	MinExposures   int64     `json:"min_exposures" validate:"required,gte=1"`
	MinSeconds     int       `json:"min_seconds" validate:"required,gte=1"`
	Gates          []float64 `json:"gates" validate:"required,gt=0"`
}
type RampSafetyAction struct {
	OnGuardrailFail string `json:"on_guardrail_fail" mod:"trim" validate:"required"`
	OnGateFail      string `json:"on_gate_fail" mod:"trim" validate:"required"`
	OnDQFail        string `json:"on_dq_fail" mod:"trim" validate:"required"`
}
type RampDataRequirements struct {
	MinExposuresTotal      int64 `json:"min_exposures_total" validate:"required,gte=1"`
	MinExposuresPerVariant int64 `json:"min_exposures_per_variant" validate:"required,gte=1"`
	MinSecondsOnStage      int   `json:"min_seconds_on_stage" validate:"required,gte=1"`
}
type RampPlanDecisionResponse struct {
	ID             string    `json:"id"`
	ExperimentID   string    `json:"experiment_id"`
	StageFrom      int       `json:"stage_from"`
	StageTo        *int      `json:"stage_to,omitempty"`
	Action         string    `json:"action"`
	Reason         string    `json:"reason"`
	MetricID       string    `json:"metric_id,omitempty"`
	MetricValue    float64   `json:"metric_value,omitempty"`
	DecidedBy      string    `json:"decided_by"`
	ManualOperator string    `json:"manual_operator,omitempty"`
	DecidedAt      time.Time `json:"decided_at"`
}
type ListRampPlanDecisions struct {
	Decisions []RampPlanDecisionResponse `json:"decisions"`
}
