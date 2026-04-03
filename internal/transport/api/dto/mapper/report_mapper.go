package mapper

import (
	"backend/internal/application/common"
	"backend/internal/domain/entities"
	"backend/internal/transport/api/dto/response"
)

func ToReportResponse(report *common.ReportResult) response.ReportResponse {
	timeWindow := response.TimeWindow{
		Start: report.Window.Start,
		End:   report.Window.End,
	}
	metrics := make([]response.GrafanaMetricRow, 0, len(report.Metrics))
	for _, metric := range report.Metrics {
		metrics = append(metrics, response.GrafanaMetricRow{
			Value:      metric.Value,
			Variant:    metric.Variant,
			MetricID:   metric.MetricID,
			MetricName: metric.MetricName,
			MetricType: metric.MetricType,
			Users:      metric.Users,
			Events:     metric.Events,
		})
	}
	timeseries := make([]response.GrafanaTimeRow, 0, len(report.Timeseries))
	for _, ts := range report.Timeseries {
		timeseries = append(timeseries, response.GrafanaTimeRow{
			Time:       ts.Time,
			Variant:    ts.Variant,
			Value:      ts.Value,
			MetricName: ts.MetricName,
		})
	}
	return response.ReportResponse{
		ExperimentID: report.ExperimentID,
		Window:       timeWindow,
		Metrics:      metrics,
		Timeseries:   timeseries,
	}
}

func ToSegmentReportResponse(report *common.SegmentResult) response.SegmentReportResponse {
	return response.SegmentReportResponse{
		SegmentProperty: report.SegmentProperty,
		SegmentValue:    report.SegmentValue,
		MetricID:        report.MetricID,
		MetricName:      report.MetricName,
		MetricType:      report.MetricType,
		Value:           report.Value,
		Variant:         report.Variant,
	}
}

func ToInsightReportResponse(insight *common.InsightResult) response.InsightReportResponse {
	timeWindow := response.TimeWindow{
		Start: insight.TimeWindow.Start,
		End:   insight.TimeWindow.End,
	}
	var dataQuality *response.DataQualityMetrics
	if insight.DataQuality != nil {
		dq := ToDataQualityResponse(insight.DataQuality)
		dataQuality = &dq
	}
	variantReports := make(map[string]*response.VariantReport, len(insight.VariantReports))
	for k, report := range insight.VariantReports {
		if report == nil {
			continue
		}
		variantReports[k] = &response.VariantReport{
			VariantName: report.VariantName,
			Metrics:     report.Metrics,
			Users:       report.Users,
			Events:      report.Events,
		}
	}
	insightAlerts := make([]response.InsightAlert, 0, len(insight.Alerts))
	for _, alert := range insight.Alerts {
		insightAlerts = append(insightAlerts, response.InsightAlert{
			Severity:   alert.Severity,
			Type:       alert.Type,
			Message:    alert.Message,
			Value:      alert.Value,
			Variant:    alert.Variant,
			Threshold:  alert.Threshold,
			DetectedAt: alert.DetectedAt,
		})
	}
	return response.InsightReportResponse{
		ExperimentID:   insight.ExperimentID.String(),
		GeneratedAt:    insight.GeneratedAt,
		TimeWindow:     timeWindow,
		DataQuality:    dataQuality,
		VariantReports: variantReports,
		Alerts:         insightAlerts,
	}
}

func ToDataQualityResponse(report *entities.DataQualityMetrics) response.DataQualityMetrics {
	timeWindow := response.TimeWindow{
		Start: report.TimeWindow.Start,
		End:   report.TimeWindow.End,
	}
	return response.DataQualityMetrics{
		ExperimentID:         report.ExperimentID.String(),
		TimeWindow:           timeWindow,
		TotalEvents:          report.TotalEvents,
		AcceptedEvents:       report.AcceptedEvents,
		RejectedEvents:       report.RejectedEvents,
		DuplicateEvents:      report.DuplicateEvents,
		PendingAttribution:   report.PendingAttribution,
		AttributionRate:      report.AttributionRate,
		RejectionReasons:     report.RejectionReasons,
		TrafficDistribution:  report.TrafficDistribution,
		ExpectedDistribution: report.ExpectedDistribution,
		SRMChiSquare:         report.SRMChiSquare,
		SRMPValue:            report.SRMPValue,
	}
}
