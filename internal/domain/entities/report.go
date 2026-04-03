package entities

import (
	"time"

	"github.com/google/uuid"
)

type Report struct {
	ExperimentID uuid.UUID
	StartTime    time.Time
	EndTime      time.Time
	Variants     map[string]*VariantReport
}

type VariantReport struct {
	VariantName string
	Metrics     map[string]float64
	Users       int64
	Events      int64
}
type DataQualityMetrics struct {
	ExperimentID uuid.UUID
	TimeWindow   TimeWindow

	TotalEvents        int64
	AcceptedEvents     int64
	RejectedEvents     int64
	DuplicateEvents    int64
	PendingAttribution int64

	AttributionRate float64

	RejectionReasons map[string]int64

	TrafficDistribution  map[string]float64
	ExpectedDistribution map[string]float64

	SRMChiSquare float64
	SRMPValue    *float64
}

func (dq *DataQualityMetrics) SRMStatus() string {
	switch {
	case dq.SRMChiSquare > 10.83:
		return "critical"
	case dq.SRMChiSquare > 3.84:
		return "warning"
	default:
		return "ok"
	}
}

type LatencyMetrics struct {
	P50 float64 `json:"p50"`
	P95 float64 `json:"p95"`
	P99 float64 `json:"p99"`
	Avg float64 `json:"avg"`
	Max float64 `json:"max"`
}

type TimeWindow struct {
	Start time.Time
	End   time.Time
}

type GrafanaReport struct {
	ExperimentID string
	Window       TimeWindow
	Metrics      []GrafanaMetricRow
	Timeseries   []GrafanaTimeRow
}

type GrafanaMetricRow struct {
	Variant    string
	MetricID   string
	MetricName string
	MetricType string
	Value      float64
	Users      int64
	Events     int64
}

type GrafanaTimeRow struct {
	Time       string
	Variant    string
	MetricName string
	Value      float64
}

type GrafanaSegmentRow struct {
	SegmentProperty string
	SegmentValue    string
	Variant         string
	MetricID        string
	MetricName      string
	MetricType      string
	Value           float64
}

type SegmentedReport struct {
	ExperimentID uuid.UUID
	TimeWindow   TimeWindow
	Overall      *VariantReport
	Segments     map[string]map[string]*VariantReport
}

type ExperimentInsight struct {
	ExperimentID   uuid.UUID
	GeneratedAt    time.Time
	TimeWindow     TimeWindow
	DataQuality    *DataQualityMetrics
	VariantReports map[string]*VariantReport
	Alerts         []InsightAlert
}

type InsightAlert struct {
	Severity   string
	Type       string
	Message    string
	Variant    string
	Value      float64
	Threshold  float64
	DetectedAt time.Time
}
