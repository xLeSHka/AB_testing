package response

import (
	"time"
)

type GuardrailResponse struct {
	ID            string    `json:"id"`
	ExperimentID  string    `json:"experiment_id"`
	MetricID      string    `json:"metric_id"`
	Enabled       bool      `json:"enabled"`
	Direction     string    `json:"direction"`
	Threshold     float64   `json:"threshold"`
	WindowSeconds int       `json:"window_seconds"`
	Action        string    `json:"action"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
type ListGuardrailsResponse struct {
	Guardrails []GuardrailResponse `json:"guardrails"`
}
type GuardrailIncidentResponse struct {
	ID            string    `json:"id"`
	ExperimentID  string    `json:"experiment_id"`
	GuardrailID   string    `json:"guardrail_id"`
	MetricID      string    `json:"metric_id"`
	Direction     string    `json:"direction"`
	TriggeredAt   time.Time `json:"triggered_at"`
	MetricValue   float64   `json:"metric_value"`
	Threshold     float64   `json:"threshold"`
	Action        string    `json:"action"`
	WindowSeconds int       `json:"window_seconds"`
	VariantName   string    `json:"variant_name"`
}
type ListGuardrailIncidentsResponse struct {
	Incidents []GuardrailIncidentResponse `json:"incidents"`
	Total     int64
}
