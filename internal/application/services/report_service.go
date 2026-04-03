package services

import (
	"time"

	"backend/internal/application/command"
	"backend/internal/application/common"
	"backend/internal/application/interfaces"
	mapper "backend/internal/application/mappers"
	"backend/internal/application/query"
	"backend/internal/domain/entities"
	"backend/internal/domain/repositories"
	"backend/internal/infra/logger"
)

type ReportService struct {
	clickhouseRepo      repositories.ClickhouseRepository
	metricRepo          repositories.MetricRepository
	notificationService interfaces.NotificationService
	experimentRepo      repositories.ExperimentRepository
	dqService           interfaces.DataQualityService
	logger              *logger.Logger
}

func NewReportService(
	clickhouseRepo repositories.ClickhouseRepository,
	metricRepo repositories.MetricRepository,
	notificationService interfaces.NotificationService,
	experimentRepo repositories.ExperimentRepository,
	dqService interfaces.DataQualityService,
	logger *logger.Logger,
) *ReportService {
	return &ReportService{
		clickhouseRepo:      clickhouseRepo,
		metricRepo:          metricRepo,
		notificationService: notificationService,
		experimentRepo:      experimentRepo,
		dqService:           dqService,
		logger:              logger,
	}
}

func (s *ReportService) GenerateReport(generateQuery *query.GetReportQuery) (*query.GetReportQueryResult, error) {
	lg := generateQuery.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	experiment, err := s.experimentRepo.GetByID(generateQuery.Ctx, generateQuery.ExperimentID)
	if err != nil {
		log.Errorf("Get experiment by id error: %v", err)
		return nil, err
	}

	metrics, err := s.metricRepo.GetByExperiment(generateQuery.Ctx, generateQuery.ExperimentID)
	if err != nil {
		log.Errorf("Get metrics error: %v", err)
		return nil, err
	}

	report := &entities.GrafanaReport{
		ExperimentID: generateQuery.ExperimentID.String(),
		Window:       entities.TimeWindow{Start: generateQuery.Start, End: generateQuery.End},
		Metrics:      []entities.GrafanaMetricRow{},
		Timeseries:   []entities.GrafanaTimeRow{},
	}
	segmentedReport := &common.SegmentReportResult{
		Result: make([]*common.SegmentResult, 0),
	}
	variantUsers := make(map[string]int64)
	variantEvents := make(map[string]int64)
	log.Infof("[METRICS] %d", len(metrics))
	for _, metric := range metrics {
		values, timeseries, segmented, err := s.clickhouseRepo.GetMetricValue(generateQuery.Ctx, generateQuery.ExperimentID, *metric, generateQuery.Start, generateQuery.End, generateQuery.SegmentProperty, generateQuery.Interval, generateQuery.IntervalValue)
		if err != nil {
			log.Warnf("Get metric value error: %v", err)
			continue
		}
		if values != nil && timeseries != nil {
			for _, variant := range experiment.Variants {
				users, events, err := s.clickhouseRepo.GetVariantStats(generateQuery.Ctx, generateQuery.ExperimentID, variant.Name, generateQuery.Start, generateQuery.End)
				if err != nil {
					log.Warnf("Get variant stats error: %v", err)
					continue
				}
				//nolint:gosec
				variantUsers[variant.Name] = users
				//nolint:gosec
				variantEvents[variant.Name] = events
			}

			for variantName, value := range values {
				report.Metrics = append(report.Metrics, entities.GrafanaMetricRow{
					Variant:    variantName,
					MetricID:   metric.ID.String(),
					MetricName: metric.Name,
					MetricType: string(metric.Type),
					Value:      value,
					Users:      variantUsers[variantName],
					Events:     variantEvents[variantName],
				})
			}
			for _, pt := range timeseries {
				report.Timeseries = append(report.Timeseries, entities.GrafanaTimeRow{
					Time:       pt.Timestamp.UTC().Format(time.RFC3339),
					Variant:    pt.Variant,
					MetricName: metric.Name,
					Value:      pt.Value,
				})
			}
		} else {
			for segmentValue, variantMetrics := range segmented {
				for variant, value := range variantMetrics {
					segmentedReport.Result = append(segmentedReport.Result, &common.SegmentResult{
						SegmentProperty: generateQuery.SegmentProperty,
						SegmentValue:    segmentValue,
						Variant:         variant,
						MetricID:        metric.ID.String(),
						MetricName:      metric.Name,
						MetricType:      string(metric.Type),
						Value:           value,
					})
				}
			}
		}
	}
	return &query.GetReportQueryResult{
		Report:          mapper.NewReportFromEntity(report),
		SegmentedReport: segmentedReport,
	}, nil
}

func (s *ReportService) GenerateInsight(generateQuery *query.GetInsightQuery) (*query.GetInsightQueryResult, error) {
	lg := generateQuery.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	experiment, err := s.experimentRepo.GetByID(generateQuery.Ctx, generateQuery.ExperimentID)
	if err != nil {
		log.Errorf("Get experiment by id error: %v", err)
		return nil, err
	}

	insight := &entities.ExperimentInsight{
		ExperimentID:   generateQuery.ExperimentID,
		GeneratedAt:    time.Now(),
		TimeWindow:     entities.TimeWindow{Start: generateQuery.Start, End: generateQuery.End},
		VariantReports: make(map[string]*entities.VariantReport),
		Alerts:         []entities.InsightAlert{},
	}

	dq, err := s.dqService.GetDataQuality(&query.GetDataQualityQuery{
		Ctx: generateQuery.Ctx, ExperimentID: generateQuery.ExperimentID, Start: generateQuery.Start, End: generateQuery.End,
	})
	if err == nil {
		insight.DataQuality = dq.Result
		insight.Alerts = append(insight.Alerts, buildDQAlerts(dq.Result)...)
		for _, alert := range insight.Alerts {
			err = s.notificationService.SendNotification(&command.SendNotificationCommand{
				Ctx:            generateQuery.Ctx,
				ExperimentID:   generateQuery.ExperimentID,
				UserID:         generateQuery.UserID,
				ExperimentName: experiment.Name,
				Severity:       alert.Severity,
				Message:        alert.Message,
				Timestamp:      time.Now(),
				Event:          entities.DQAlerts,
			})
			if err != nil {
				log.Errorf("Send notification error: %v", err)
				return nil, err
			}
		}

	} else {
		log.Warnf("Get data quality error: %v", err)
	}

	metrics, err := s.metricRepo.GetByExperiment(generateQuery.Ctx, generateQuery.ExperimentID)
	if err != nil {
		log.Errorf("Get metrics error: %v", err)
		return nil, err
	}

	for _, variant := range experiment.Variants {
		insight.VariantReports[variant.Name] = &entities.VariantReport{
			VariantName: variant.Name,
			Metrics:     make(map[string]float64),
		}
	}

	for _, metric := range metrics {
		values, _, _, err := s.clickhouseRepo.GetMetricValue(generateQuery.Ctx, generateQuery.ExperimentID, *metric, generateQuery.Start, generateQuery.End, "", "HOUR", 1)
		if err != nil {
			log.Warnf("Get metric time series error: %v", err)
			continue
		}
		for variantName, value := range values {
			if vr, ok := insight.VariantReports[variantName]; ok {
				vr.Metrics[metric.Name] = value
			}
		}
	}

	return &query.GetInsightQueryResult{
		Result: mapper.NewInsightFromEntity(insight),
	}, nil
}

func buildDQAlerts(dq *entities.DataQualityMetrics) []entities.InsightAlert {
	var alerts []entities.InsightAlert
	now := time.Now()

	if dq.AcceptedEvents < 1000 {
		alerts = append(alerts, entities.InsightAlert{
			Severity: "warning", Type: "low_traffic",
			Message: "Low traffic: results may not be statistically significant.",
			Value:   float64(dq.AcceptedEvents), Threshold: 1000, DetectedAt: now,
		})
	}

	if dq.TotalEvents > 0 {
		rejRate := float64(dq.RejectedEvents) / float64(dq.TotalEvents)
		if rejRate > 0.10 {
			alerts = append(alerts, entities.InsightAlert{
				Severity: "warning", Type: "high_rejection",
				Message: "High event rejection rate. Check event validation rules.",
				Value:   rejRate, Threshold: 0.10, DetectedAt: now,
			})
		}
	}

	if dq.AttributionRate < 0.80 && dq.AcceptedEvents > 100 {
		alerts = append(alerts, entities.InsightAlert{
			Severity: "warning", Type: "low_attribution",
			Message: "Low attribution rate. Many events are waiting for exposure.",
			Value:   dq.AttributionRate, Threshold: 0.80, DetectedAt: now,
		})
	}

	switch dq.SRMStatus() {
	case "critical":
		alerts = append(alerts, entities.InsightAlert{
			Severity: "critical", Type: "srm",
			Message: "Critical SRM: traffic distribution is highly skewed. Results are unreliable.",
			Value:   dq.SRMChiSquare, Threshold: 10.83, DetectedAt: now,
		})
	case "warning":
		alerts = append(alerts, entities.InsightAlert{
			Severity: "warning", Type: "srm",
			Message: "Possible SRM detected. Traffic distribution differs from expected weights.",
			Value:   dq.SRMChiSquare, Threshold: 3.84, DetectedAt: now,
		})
	}

	return alerts
}
