package services

import (
	"github.com/google/uuid"

	"backend/internal/application/command"
	"backend/internal/application/common"
	mapper "backend/internal/application/mappers"
	"backend/internal/application/query"
	"backend/internal/domain/entities"
	"backend/internal/domain/repositories"
	"backend/internal/infra/logger"
)

type LearningService struct {
	learningRepo   repositories.LearningRepository
	experimentRepo repositories.ExperimentRepository
	userRepo       repositories.UserRepository
	logger         *logger.Logger
}

func NewLearningService(
	userRepo repositories.UserRepository,
	notifRepo repositories.LearningRepository,
	experimentRepo repositories.ExperimentRepository,
	logger *logger.Logger,
) *LearningService {
	return &LearningService{
		userRepo:       userRepo,
		learningRepo:   notifRepo,
		experimentRepo: experimentRepo,
		logger:         logger,
	}
}

func (s *LearningService) GetLearningVersions(getQuery *query.GetLearningVersionsQuery) (*query.GetLearningVersionsQueryResult, error) {
	lg := getQuery.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	experiment, err := s.experimentRepo.GetByID(getQuery.Ctx, getQuery.ExperimentID)
	if err != nil {
		log.Errorf("GetLearningVersions error: %v", err)
		return nil, err
	}
	if getQuery.ChangedBy != uuid.Nil {

		_, err = s.userRepo.GetByID(getQuery.Ctx, getQuery.ChangedBy)
		if err != nil {
			log.Errorf("GetLearningVersions error: %v", err)
			return nil, err
		}
	}
	versions, err := s.learningRepo.GetLearningVersions(getQuery.Ctx, experiment.ID, getQuery.ChangedBy, entities.NewPaginationFilter(
		getQuery.Page, getQuery.Size))
	if err != nil {
		log.Errorf("GetLearningVersions error: %v", err)
		return nil, err
	}
	total, err := s.learningRepo.GetTotalVersions(getQuery.Ctx, experiment.ID, getQuery.ChangedBy)
	if err != nil {
		log.Errorf("GetLearningVersions error: %v", err)
		return nil, err
	}
	res := make([]*common.LearningVersionResult, 0, len(versions))
	for _, version := range versions {
		res = append(res, mapper.NewLearningVersionFromEntity(version))
	}
	return &query.GetLearningVersionsQueryResult{
		Result: res,
		Total:  total,
	}, nil
}

func (s *LearningService) GetVersion(getQuery *query.GetLearningVersionQuery) (*query.GetLearningVersionQueryResult, error) {
	lg := getQuery.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	learningVersion, err := s.learningRepo.GetLearningVersion(getQuery.Ctx, getQuery.Id, getQuery.ExperimentID)
	if err != nil {
		log.Errorf("GetVersion error: %v", err)
		return nil, err
	}
	return &query.GetLearningVersionQueryResult{
		Result: mapper.NewLearningVersionFromEntity(learningVersion),
	}, nil
}

func (s *LearningService) CreateLearning(createCommand *command.CreateLearningCommand) (*command.CreateLearningCommandResult, error) {
	lg := createCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	experiment, err := s.experimentRepo.GetByID(createCommand.Ctx, createCommand.ExperimentID)
	if err != nil {
		log.Errorf("Getting experiment failed with error: %v", err)
		return nil, err
	}
	learning := entities.NewLearning(
		createCommand.ExperimentID,
		createCommand.MetricID,
		createCommand.Result,
		createCommand.Action,
		createCommand.Hypothesis,
		createCommand.Outcome,
		createCommand.Insights,
		experiment.FlagKey,
		experiment.TargetingRules,
		experiment.LayerID,
		createCommand.Reason,
		createCommand.CreatedBy,
	)
	err = s.learningRepo.Create(createCommand.Ctx, learning)
	if err != nil {
		log.Errorf("Error creating rule: %v", err)
		return nil, err
	}
	result := &command.CreateLearningCommandResult{
		Result: mapper.NewLearningFromEntity(learning),
	}
	return result, nil
}

func (s *LearningService) GetByExperimentID(getQuery *query.GetLearningByIDQuery) (*query.GetLearningByIDQueryResult, error) {
	lg := getQuery.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	learning, err := s.learningRepo.GetByExperimentID(getQuery.Ctx, getQuery.ID)
	if err != nil {
		log.Errorf("Error getting rule: %v", err)
		return nil, err
	}
	return &query.GetLearningByIDQueryResult{
		Result: mapper.NewLearningFromEntity(learning),
	}, nil
}

func (s *LearningService) Update(updateCommand *command.UpdateLearningCommand) (*command.UpdateLearningCommandResult, error) {
	lg := updateCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	experiment, err := s.experimentRepo.GetByID(updateCommand.Ctx, updateCommand.ExperimentID)
	if err != nil {
		log.Errorf("Getting experiment failed with error: %v", err)
		return nil, err
	}
	learning, err := s.learningRepo.GetByExperimentID(updateCommand.Ctx, updateCommand.ExperimentID)
	if err != nil {
		log.Errorf("Error getting learning: %v", err)
		return nil, err
	}
	learning.Update(
		updateCommand.MetricID,
		updateCommand.Result,
		updateCommand.Action,
		updateCommand.Hypothesis,
		updateCommand.Outcome,
		updateCommand.Insights,
		experiment.TargetingRules,
		experiment.LayerID,
		updateCommand.Reason,
		updateCommand.CreatedBy,
	)
	err = s.learningRepo.Update(updateCommand.Ctx, learning)
	if err != nil {
		log.Errorf("Error creating rule: %v", err)
		return nil, err
	}
	result := &command.UpdateLearningCommandResult{
		Result: mapper.NewLearningFromEntity(learning),
	}
	return result, nil
}

func (s *LearningService) FindSimilar(getQuery *query.FindSimilarQuery) (*query.FindSimilarQueryResult, error) {
	lg := getQuery.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	experiment, err := s.experimentRepo.GetByID(getQuery.Ctx, getQuery.ID)
	if err != nil {
		log.Errorf("Error getting rule: %v", err)
		return nil, err
	}
	similar, err := s.learningRepo.FindSimilar(getQuery.Ctx, experiment.ID, getQuery.Limit)
	if err != nil {
		log.Errorf("Error updating rule: %v", err)
		return nil, err
	}
	res := make([]*common.LearningResult, 0, len(similar))
	for _, v := range similar {
		res = append(res, mapper.NewLearningFromEntity(v))
	}
	return &query.FindSimilarQueryResult{
		Result: res,
	}, nil
}
