package response

import (
	"time"
)

type MetricResponse struct {
	ID                  string    `json:"id"`
	Name                string    `json:"name"`
	NumeratorEvent      string    `json:"numerator_event,omitempty"`
	DenominatorEvent    string    `json:"denominator_event,omitempty"`
	ValueProperty       string    `json:"value_property,omitempty"`
	MetricType          string    `json:"metric_type"`
	Percentile          float64   `json:"percentile,omitempty"`
	RequiresAttribution bool      `json:"requires_attribution"`
	ExperimentID        string    `json:"experiment_id"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}
type ListMetricsResponse struct {
	Metrics []MetricResponse `json:"metrics"`
}
