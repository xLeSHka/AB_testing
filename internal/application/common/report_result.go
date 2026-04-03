package common

import (
	"time"

	"github.com/google/uuid"

	"backend/internal/domain/entities"
)

type ReportResult struct {
	ExperimentID string
	Window       entities.TimeWindow
	Metrics      []entities.GrafanaMetricRow
	Timeseries   []entities.GrafanaTimeRow
}
type InsightResult struct {
	ExperimentID   uuid.UUID
	GeneratedAt    time.Time
	TimeWindow     entities.TimeWindow
	DataQuality    *entities.DataQualityMetrics
	VariantReports map[string]*entities.VariantReport
	Alerts         []entities.InsightAlert
}

type SegmentResult struct {
	SegmentProperty string
	SegmentValue    string
	Variant         string
	MetricID        string
	MetricName      string
	MetricType      string
	Value           float64
}
type SegmentReportResult struct {
	Result []*SegmentResult
}
