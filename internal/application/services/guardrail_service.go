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

type GuardrailService struct {
	guardrailRepository  repositories.GuardrailRepository
	experimentRepository repositories.ExperimentRepository
	logger               *logger.Logger
}

func NewGuardrailService(guardrailRepository repositories.GuardrailRepository, experimentRepository repositories.ExperimentRepository, logger *logger.Logger) *GuardrailService {
	return &GuardrailService{
		guardrailRepository:  guardrailRepository,
		experimentRepository: experimentRepository,
		logger:               logger,
	}
}

func (s *GuardrailService) CreateGuardrail(createGuardrailCommand *command.CreateGuardrailCommand) (*command.CreateGuardrailCommandResult, error) {
	lg := createGuardrailCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	guardrail := entities.NewGuardrail(
		createGuardrailCommand.ExperimentID,
		createGuardrailCommand.MetricID,
		createGuardrailCommand.UserID,
		createGuardrailCommand.Direction,
		createGuardrailCommand.Threshold,
		createGuardrailCommand.WindowSeconds,
		createGuardrailCommand.Action,
		createGuardrailCommand.Enabled,
	)
	err := s.guardrailRepository.Create(createGuardrailCommand.Ctx, guardrail)
	if err != nil {
		log.Errorf("Failed to create guardrail: %v", err)
		return nil, err
	}
	log.Infof("[GUARDRAIL] Created guardrail: %v", guardrail)
	result := &command.CreateGuardrailCommandResult{
		Result: mapper.NewGuardrailResultFromEntity(guardrail),
	}
	return result, nil
}

func (s *GuardrailService) GetGuardrailByID(getGuardrailByID *query.GetGuardrailByIDQuery) (*query.GetGuardrailByIDQueryResult, error) {
	lg := getGuardrailByID.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	guardrail, err := s.guardrailRepository.GetByID(getGuardrailByID.Ctx, getGuardrailByID.ID, getGuardrailByID.ExperimentID)
	if err != nil {
		log.Errorf("Failed to get guardrail by id: %v", err)
		return nil, err
	}
	result := &query.GetGuardrailByIDQueryResult{
		Result: mapper.NewGuardrailResultFromEntity(guardrail),
	}
	return result, nil
}

func (s *GuardrailService) GetAllGuardrails(getGuardrailsByExperimentQuery *query.GetAllGuardrailsQuery) (*query.GetAllGuardrailsQueryResult, error) {
	lg := getGuardrailsByExperimentQuery.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	experiment, err := s.experimentRepository.GetByID(getGuardrailsByExperimentQuery.Ctx, getGuardrailsByExperimentQuery.ExperimentID)
	if err != nil {
		log.Errorf("Failed to get guardrails by id: %v", err)
		return nil, err
	}
	guardrails, err := s.guardrailRepository.GetByExperiment(getGuardrailsByExperimentQuery.Ctx, experiment.ID, getGuardrailsByExperimentQuery.Enabled)
	if err != nil {
		log.Errorf("Failed to get guardrails: %v", err)
		return nil, err
	}
	res := make([]*common.GuardrailResult, 0, len(guardrails))
	for _, guardrail := range guardrails {
		res = append(res, mapper.NewGuardrailResultFromEntity(guardrail))
	}
	return &query.GetAllGuardrailsQueryResult{
		Result: res,
	}, nil
}

func (s *GuardrailService) UpdateGuardrail(updateCommand *command.UpdateGuardrailCommand) (*command.UpdateGuardrailCommandResult, error) {
	lg := updateCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	guardrail, err := s.guardrailRepository.GetByID(updateCommand.Ctx, updateCommand.ID, updateCommand.ExperimentID)
	if err != nil {
		log.Errorf("Failed to get guardrail by id: %v", err)
		return nil, err
	}
	guardrail.Update(
		updateCommand.MetricID,
		updateCommand.Direction,
		updateCommand.Threshold,
		updateCommand.WindowSeconds,
		updateCommand.Action,
		updateCommand.Enabled,
	)
	err = s.guardrailRepository.Update(updateCommand.Ctx, guardrail)
	if err != nil {
		log.Errorf("Failed to update guardrail: %v", err)
		return nil, err
	}
	result := &command.UpdateGuardrailCommandResult{
		Result: mapper.NewGuardrailResultFromEntity(guardrail),
	}
	return result, nil
}

func (s *GuardrailService) DeleteGuardrail(deleteGuardrailCommand *command.DeleteGuardrailCommand) error {
	lg := deleteGuardrailCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	experiment, err := s.experimentRepository.GetByID(deleteGuardrailCommand.Ctx, deleteGuardrailCommand.ExperimentID)
	if err != nil {
		log.Errorf("Failed to get guardrail by id: %v", err)
		return err
	}
	err = s.guardrailRepository.Delete(deleteGuardrailCommand.Ctx, deleteGuardrailCommand.ID, experiment.ID)
	if err != nil {
		log.Errorf("Failed to delete metric: %v", err)
		return err
	}
	return nil
}

func (s *GuardrailService) GetGuardrailIncidents(getGuardrailIncidents *query.GetGuardrailIncidentsQuery) (*query.GetGuardrailIncidentsQueryResult, error) {
	lg := getGuardrailIncidents.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	experiment, err := s.experimentRepository.GetByID(getGuardrailIncidents.Ctx, getGuardrailIncidents.ExperimentID)
	if err != nil {
		log.Errorf("Failed to get guardrails by id: %v", err)
		return nil, err
	}
	incidents, err := s.guardrailRepository.GetIncidents(
		getGuardrailIncidents.Ctx,
		experiment.ID,
		entities.NewPaginationFilter(getGuardrailIncidents.Size, getGuardrailIncidents.Page))
	if err != nil {
		log.Errorf("Failed to get incidents: %v", err)
		return nil, err
	}
	total, err := s.guardrailRepository.GetIncidentsTotal(getGuardrailIncidents.Ctx, getGuardrailIncidents.ExperimentID)
	if err != nil {
		log.Errorf("Failed to get incidents total: %v", err)
		return nil, err
	}
	res := make([]*common.GuardrailIncidentResult, 0, len(incidents))
	for _, incident := range incidents {
		res = append(res, mapper.NewGuardrailIncidentFromEntity(incident))
	}
	return &query.GetGuardrailIncidentsQueryResult{
		Result: res,
		Total:  total,
	}, nil
}
