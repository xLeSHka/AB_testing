package services

import (
	"context"

	command "backend/internal/application/command"
	"backend/internal/application/common"
	mapper "backend/internal/application/mappers"
	"backend/internal/application/query"
	"backend/internal/domain/entities"
	"backend/internal/domain/repositories"
	"backend/internal/infra/logger"
)

type MetricService struct {
	metricRepository repositories.MetricRepository
	experimentRepo   repositories.ExperimentRepository
	eventRepo        repositories.EventRepository
	logger           *logger.Logger
}

func NewMetricService(metricRepository repositories.MetricRepository, eventRepository repositories.EventRepository, experimentRepository repositories.ExperimentRepository, logger *logger.Logger) *MetricService {
	return &MetricService{
		metricRepository: metricRepository,
		experimentRepo:   experimentRepository,
		eventRepo:        eventRepository,
		logger:           logger,
	}
}

func (s *MetricService) CreateMetric(createMetricCommand *command.CreateMetricCommand) (*command.CreateMetricCommandResult, error) {
	lg := createMetricCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	if createMetricCommand.DenominatorEvent != "" {
		_, err := s.eventRepo.GetEventTypeByKey(createMetricCommand.Ctx, createMetricCommand.DenominatorEvent)
		if err != nil {
			log.Errorf("error getting event by key: %v", err)
			return nil, err
		}
	}
	if createMetricCommand.NumeratorEvent != "" {
		_, err := s.eventRepo.GetEventTypeByKey(createMetricCommand.Ctx, createMetricCommand.NumeratorEvent)
		if err != nil {
			log.Errorf("error getting event by key: %v", err)
			return nil, err
		}
	}
	metric, err := entities.NewMetric(
		createMetricCommand.Name,
		createMetricCommand.NumeratorEvent,
		createMetricCommand.DenominatorEvent,
		createMetricCommand.ValueProperty,
		createMetricCommand.MetricType,
		createMetricCommand.Percentile,
		createMetricCommand.RequiresAttribution,
		createMetricCommand.ExperimentID,
	)
	if err != nil {
		log.Errorf("Failed to create metric: %v", err)
		return nil, err
	}
	err = s.metricRepository.Create(createMetricCommand.Ctx, metric)
	if err != nil {
		log.Errorf("Failed to create metric: %v", err)
		return nil, err
	}
	result := &command.CreateMetricCommandResult{
		Result: mapper.NewMetricFromEntity(metric),
	}
	return result, nil
}

func (s *MetricService) GetMetricByID(getMetricByID *query.GetMetricByID) (*query.GetMetricByIDResult, error) {
	lg := getMetricByID.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	metric, err := s.metricRepository.GetByID(getMetricByID.Ctx, getMetricByID.MetricID, getMetricByID.ExperimentID)
	if err != nil {
		log.Errorf("Failed to get metric by id: %v", err)
		return nil, err
	}
	result := &query.GetMetricByIDResult{
		Result: mapper.NewMetricFromEntity(metric),
	}
	return result, nil
}

func (s *MetricService) GetMetricsByExperiment(getMetricsByExperimentQuery *query.GetMetricsByExperimentQuery) (*query.GetMetricsByExperimentResult, error) {
	lg := getMetricsByExperimentQuery.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	experiment, err := s.experimentRepo.GetByID(context.Background(), getMetricsByExperimentQuery.ExperimentID)
	if err != nil {
		log.Errorf("Failed to get metric by id: %v", err)
		return nil, err
	}
	metrics, err := s.metricRepository.GetByExperiment(getMetricsByExperimentQuery.Ctx, experiment.ID)
	if err != nil {
		log.Errorf("Failed to get metrics: %v", err)
		return nil, err
	}
	res := make([]*common.MetricResult, 0, len(metrics))
	for _, metric := range metrics {
		res = append(res, mapper.NewMetricFromEntity(metric))
	}
	return &query.GetMetricsByExperimentResult{
		Result: res,
	}, nil
}

func (s *MetricService) GetAllMetrics(ctx context.Context) (*query.GetAllMetricsQueryResult, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}

	metrics, err := s.metricRepository.GetAllMetrics(ctx)
	if err != nil {
		log.Errorf("Failed to get metrics: %v", err)
		return nil, &entities.DomainError{
			Message: err.Error(),
			Err:     err,
		}
	}
	res := make([]*common.MetricResult, 0, len(metrics))
	for _, event := range metrics {
		res = append(res, mapper.NewMetricFromEntity(event))
	}
	return &query.GetAllMetricsQueryResult{
		Result: res,
	}, nil
}

func (s *MetricService) UpdateMetric(updateMetricCommand *command.UpdateMetricCommand) (*command.UpdateMetricCommandResult, error) {
	lg := updateMetricCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	metric, err := s.metricRepository.GetByID(updateMetricCommand.Ctx, updateMetricCommand.ID, updateMetricCommand.ExperimentID)
	if err != nil {
		log.Errorf("Failed to get metric by id: %v", err)
		return nil, err
	}
	if updateMetricCommand.DenominatorEvent != "" {
		_, err := s.eventRepo.GetEventTypeByKey(updateMetricCommand.Ctx, updateMetricCommand.DenominatorEvent)
		if err != nil {
			log.Errorf("error getting event by key: %v", err)
			return nil, err
		}
	}
	if updateMetricCommand.NumeratorEvent != "" {
		_, err := s.eventRepo.GetEventTypeByKey(updateMetricCommand.Ctx, updateMetricCommand.NumeratorEvent)
		if err != nil {
			log.Errorf("error getting event by key: %v", err)
			return nil, err
		}
	}
	err = metric.Update(
		updateMetricCommand.Name,
		updateMetricCommand.NumeratorEvent,
		updateMetricCommand.DenominatorEvent,
		updateMetricCommand.ValueProperty,
		updateMetricCommand.MetricType,
		updateMetricCommand.Percentile,
		updateMetricCommand.RequiresAttribution,
	)
	if err != nil {
		log.Errorf("Failed to update metric: %v", err)
		return nil, err
	}
	err = s.metricRepository.Update(updateMetricCommand.Ctx, metric)
	if err != nil {
		log.Errorf("Failed to update metric: %v", err)
		return nil, err
	}
	result := &command.UpdateMetricCommandResult{
		Result: mapper.NewMetricFromEntity(metric),
	}
	return result, nil
}

func (s *MetricService) DeleteMetric(deleteMetricCommand *command.DeleteMetricCommand) error {
	lg := deleteMetricCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	experiment, err := s.experimentRepo.GetByID(context.Background(), deleteMetricCommand.ExperimentID)
	if err != nil {
		log.Errorf("Failed to get experiment by id: %v", err)
		return err
	}
	err = s.metricRepository.Delete(deleteMetricCommand.Ctx, deleteMetricCommand.ID, experiment.ID)
	if err != nil {
		log.Errorf("Failed to delete metric: %v", err)
		return err
	}
	return nil
}
