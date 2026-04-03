package response

import (
	"time"
)

type LearningResponse struct {
	ExperimentID   string    `json:"experiment_id"`
	Hypothesis     string    `json:"hypothesis"`
	MetricID       string    `json:"metric_id"`
	Result         string    `json:"result"`
	Action         string    `json:"action"`
	Outcome        string    `json:"outcome"`
	Reason         string    `json:"reason"`
	Insights       string    `json:"insights"`
	FlagKey        string    `json:"flag_key"`
	LayerID        string    `json:"layer_id,omitempty"`
	Target         string    `json:"target"`
	GuardrailsUsed []string  `json:"guardrails_used,omitempty"`
	MetricTypes    []string  `json:"metric_types,omitempty"`
	CreatedBy      string    `json:"created_by"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type ListLearningResponse struct {
	Learnings []LearningResponse `json:"learnings"`
}
type LearningVersionResponse struct {
	ID           string      `json:"id"`
	ExperimentID string      `json:"experiment_id"`
	ChangedBy    string      `json:"changed_by"`
	CreatedAt    time.Time   `json:"created_at"`
	ChangeReason string      `json:"change_reason"`
	Snapshot     interface{} `json:"snapshot"`
}
type ListLearningVersionsResponse struct {
	Versions []LearningVersionResponse `json:"versions"`
	Total    int64                     `json:"total"`
}
