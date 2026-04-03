package response

import (
	"time"
)

type TimeWindow struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}
type DataQualityMetrics struct {
	ExperimentID         string             `json:"experiment_id"`
	TimeWindow           TimeWindow         `json:"time_window"`
	TotalEvents          int64              `json:"total_events"`
	AcceptedEvents       int64              `json:"accepted_events"`
	RejectedEvents       int64              `json:"rejected_events"`
	DuplicateEvents      int64              `json:"duplicate_events"`
	PendingAttribution   int64              `json:"pending_attribution"`
	AttributionRate      float64            `json:"attribution_rate"`
	RejectionReasons     map[string]int64   `json:"rejection_reasons"`
	TrafficDistribution  map[string]float64 `json:"traffic_distribution"`
	ExpectedDistribution map[string]float64 `json:"expected_distribution"`
	SRMChiSquare         float64            `json:"srm_chi_square"`
	SRMPValue            *float64           `json:"srm_p_value"`
}
type GrafanaMetricRow struct {
	Variant    string  `json:"variant"`
	MetricID   string  `json:"metric_id"`
	MetricName string  `json:"metric_name"`
	MetricType string  `json:"metric_type"`
	Value      float64 `json:"value"`
	Users      int64   `json:"users"`
	Events     int64   `json:"events"`
}
type GrafanaTimeRow struct {
	Time       string  `json:"time"`
	Variant    string  `json:"variant"`
	MetricName string  `json:"metric_name"`
	Value      float64 `json:"value"`
}
type ReportResponse struct {
	ExperimentID string             `json:"experiment_id"`
	Window       TimeWindow         `json:"window"`
	Metrics      []GrafanaMetricRow `json:"metrics"`
	Timeseries   []GrafanaTimeRow   `json:"timeseries"`
}
type SegmentReportResponse struct {
	SegmentProperty string  `json:"segment_property"`
	SegmentValue    string  `json:"segment_value"`
	Variant         string  `json:"variant"`
	MetricID        string  `json:"metric_id"`
	MetricName      string  `json:"metric_name"`
	MetricType      string  `json:"metric_type"`
	Value           float64 `json:"value"`
}
type VariantReport struct {
	VariantName string             `json:"variant_name"`
	Metrics     map[string]float64 `json:"metrics"`
	Users       int64              `json:"users"`
	Events      int64              `json:"events"`
}
type InsightAlert struct {
	Severity   string    `json:"severity"`
	Type       string    `json:"type"`
	Message    string    `json:"message"`
	Variant    string    `json:"variant"`
	Value      float64   `json:"value"`
	Threshold  float64   `json:"threshold"`
	DetectedAt time.Time `json:"detected_at"`
}

type SegmentedReportResponse struct {
	Result []SegmentReportResponse `json:"result"`
}
type InsightReportResponse struct {
	ExperimentID   string                    `json:"experiment_id"`
	GeneratedAt    time.Time                 `json:"generated_at"`
	TimeWindow     TimeWindow                `json:"time_window"`
	DataQuality    *DataQualityMetrics       `json:"data_quality"`
	VariantReports map[string]*VariantReport `json:"variant_reports"`
	Alerts         []InsightAlert            `json:"alerts"`
}
