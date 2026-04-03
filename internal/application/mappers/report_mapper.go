package mappers

import (
	"backend/internal/application/common"
	"backend/internal/domain/entities"
)

func NewInsightFromEntity(insight *entities.ExperimentInsight) *common.InsightResult {
	return &common.InsightResult{
		ExperimentID:   insight.ExperimentID,
		GeneratedAt:    insight.GeneratedAt,
		TimeWindow:     insight.TimeWindow,
		DataQuality:    insight.DataQuality,
		VariantReports: insight.VariantReports,
		Alerts:         insight.Alerts,
	}
}

func NewReportFromEntity(report *entities.GrafanaReport) *common.ReportResult {
	if report == nil {
		return nil
	}
	return &common.ReportResult{
		ExperimentID: report.ExperimentID,
		Window:       report.Window,
		Metrics:      report.Metrics,
		Timeseries:   report.Timeseries,
	}
}

func NewReportSegmentFromEntity(reportSegment *entities.GrafanaSegmentRow) *common.SegmentResult {
	return &common.SegmentResult{
		SegmentProperty: reportSegment.SegmentProperty,
		SegmentValue:    reportSegment.SegmentValue,
		Variant:         reportSegment.Variant,
		MetricName:      reportSegment.MetricName,
		MetricType:      reportSegment.MetricType,
		MetricID:        reportSegment.MetricID,
		Value:           reportSegment.Value,
	}
}
