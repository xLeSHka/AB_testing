package services

import (
	"backend/internal/application/command"
	"backend/internal/application/common"
	mapper "backend/internal/application/mappers"
	"backend/internal/application/query"
	"backend/internal/domain/entities"
	"backend/internal/domain/repositories"
	"backend/internal/infra/logger"
)

type FeatureService struct {
	featureRepository repositories.FeatureRepository
	logger            *logger.Logger
}

func NewFeatureService(featureRepository repositories.FeatureRepository, logger *logger.Logger) *FeatureService {
	return &FeatureService{
		featureRepository: featureRepository,
		logger:            logger,
	}
}

func (s *FeatureService) CreateFeature(featureCommand *command.CreateFeatureCommand) (*command.CreateFeatureCommandResult, error) {
	lg := featureCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	feature, err := entities.NewFeature(
		featureCommand.Key,
		featureCommand.Description,
		featureCommand.Type,
		featureCommand.DefaultValue,
	)
	if err != nil {
		log.Errorf("Failed to create feature: %v", err)
		return nil, err
	}
	createdFeature, err := s.featureRepository.Create(featureCommand.Ctx, feature)
	if err != nil {
		log.Errorf("Failed to create feature: %v", err)
		return nil, err
	}
	result := &command.CreateFeatureCommandResult{
		Result: mapper.NewFeatureResultFromEntity(createdFeature),
	}
	return result, nil
}

func (s *FeatureService) UpdateFeatureDefaultValue(featureCommand *command.UpdateFeatureDefaultValueCommand) (*command.UpdateFeatureDefaultValueCommandResult, error) {
	lg := featureCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	feature, err := s.featureRepository.GetByID(featureCommand.Ctx, featureCommand.ID)
	if err != nil {
		log.Errorf("Failed to get feature: %v", err)
		return nil, err
	}
	if err := feature.UpdateDefaultValue(featureCommand.DefaultValue); err != nil {
		log.Errorf("Failed to update default value: %v", err)
		return nil, err
	}
	updatedFeature, err := s.featureRepository.Update(featureCommand.Ctx, feature)
	if err != nil {
		log.Errorf("Failed to update feature: %v", err)
		return nil, err
	}
	result := &command.UpdateFeatureDefaultValueCommandResult{
		Result: mapper.NewFeatureResultFromEntity(updatedFeature),
	}
	return result, nil
}

func (s *FeatureService) GetFeatureByID(featureQuery *query.GetFeatureByIDQuery) (*query.GetFeatureByIDQueryResult, error) {
	lg := featureQuery.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	feature, err := s.featureRepository.GetByID(featureQuery.Ctx, featureQuery.ID)
	if err != nil {
		log.Errorf("Failed to get feature: %v", err)
		return nil, err
	}
	result := &query.GetFeatureByIDQueryResult{
		Result: mapper.NewFeatureResultFromEntity(feature),
	}
	return result, nil
}

func (s *FeatureService) GetFeatureByKey(featureQuery *query.GetFeatureByKeyQuery) (*query.GetFeatureByKeyQueryResult, error) {
	lg := featureQuery.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	feature, err := s.featureRepository.GetByKey(featureQuery.Ctx, featureQuery.Key)
	if err != nil {
		log.Errorf("Failed to get feature: %v", err)
		return nil, err

	}
	result := &query.GetFeatureByKeyQueryResult{
		Result: mapper.NewFeatureResultFromEntity(feature),
	}
	return result, nil
}

func (s *FeatureService) GetAllFeature(featureQuery *query.GetAllFeatureQuery) (*query.GetAllFeatureQueryResult, error) {
	lg := featureQuery.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	features, err := s.featureRepository.GetAll(featureQuery.Ctx,
		entities.NewPaginationFilter(featureQuery.Size, featureQuery.Page),
	)
	if err != nil {
		log.Errorf("Failed to get features: %v", err)
		return nil, err
	}
	total, err := s.featureRepository.GetTotal(featureQuery.Ctx)
	if err != nil {
		log.Errorf("Failed to get total: %v", err)
		return nil, err
	}
	results := make([]*common.FeatureResult, 0, len(features))
	for _, feature := range features {
		results = append(results, mapper.NewFeatureResultFromEntity(feature))
	}
	result := &query.GetAllFeatureQueryResult{
		Result: results,
		Total:  total,
	}
	return result, nil
}
