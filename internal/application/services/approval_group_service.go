package services

import (
	"errors"

	"github.com/google/uuid"

	"backend/internal/application/command"
	"backend/internal/application/common"
	mapper "backend/internal/application/mappers"
	"backend/internal/application/query"
	"backend/internal/domain/entities"
	"backend/internal/domain/repositories"
	"backend/internal/infra/logger"
)

type ApprovalGroupService struct {
	approvalGroupRepository repositories.ApprovalGroupRepository
	experimentRepository    repositories.ExperimentRepository
	userRepository          repositories.UserRepository
	logger                  *logger.Logger
}

func NewApprovalGroupService(approvalGroupRepository repositories.ApprovalGroupRepository, userRepository repositories.UserRepository, logger *logger.Logger, experimentRepository repositories.ExperimentRepository) *ApprovalGroupService {
	return &ApprovalGroupService{
		approvalGroupRepository: approvalGroupRepository,
		experimentRepository:    experimentRepository,
		userRepository:          userRepository,
		logger:                  logger,
	}
}

func (s *ApprovalGroupService) CreateApprovalGroup(createApprovalGroupCommand *command.CreateApprovalGroupCommand) (*command.CreateApprovalGroupCommandResult, error) {
	lg := createApprovalGroupCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	approvalGroup, err := entities.NewApprovalGroup(createApprovalGroupCommand.ExperimenterID, createApprovalGroupCommand.Approvers, createApprovalGroupCommand.ApprovalThreshold)
	if err != nil {
		log.Errorf("Error creating approval group entity: %s", err.Error())
		return nil, err
	}
	err = s.approvalGroupRepository.CreateApprovalGroup(createApprovalGroupCommand.Ctx, approvalGroup)
	if err != nil {
		log.Errorf("Error creating approval group: %s", err.Error())
		return nil, err
	}
	result := &command.CreateApprovalGroupCommandResult{
		Result: mapper.NewApprovalGroupResultFromEntity(approvalGroup),
	}
	return result, nil
}

func (s *ApprovalGroupService) UpdateApprovalGroup(updateApprovalGroupCommand *command.UpdateApprovalGroupCommand) (*command.UpdateApprovalGroupCommandResult, error) {
	lg := updateApprovalGroupCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	approvalGroup, err := s.approvalGroupRepository.GetApprovalGroup(updateApprovalGroupCommand.Ctx, updateApprovalGroupCommand.ExperimenterID)
	if err != nil {
		log.Errorf("Error getting approval group: %s", err.Error())
		return nil, err
	}

	if err := approvalGroup.UpdateThreshold(updateApprovalGroupCommand.ApprovalThreshold); err != nil {
		log.Errorf("Error updating approval threshold: %s", err.Error())
		return nil, err
	}
	err = s.approvalGroupRepository.UpdateApprovalGroup(updateApprovalGroupCommand.Ctx, approvalGroup)
	if err != nil {
		log.Errorf("Error updating approval group: %s", err.Error())
		return nil, err
	}
	result := &command.UpdateApprovalGroupCommandResult{
		Result: mapper.NewApprovalGroupResultFromEntity(approvalGroup),
	}
	return result, nil
}

func (s *ApprovalGroupService) GetApproveCount(getApproveCountQuery *query.GetApproveCountQuery) (*query.GetApproveCountQueryResult, error) {
	lg := getApproveCountQuery.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	experiment, err := s.experimentRepository.GetByID(getApproveCountQuery.Ctx, getApproveCountQuery.ExperimentID)
	if err != nil {
		log.Errorf("Failed to get guardrails by id: %v", err)
		return nil, err
	}
	count, err := s.approvalGroupRepository.GetApproveCount(getApproveCountQuery.Ctx, experiment.ID, getApproveCountQuery.Version, getApproveCountQuery.Decision)
	if err != nil {
		log.Errorf("Error getting approve count: %s", err.Error())
		return nil, err
	}
	result := &query.GetApproveCountQueryResult{
		Result: count,
	}
	return result, nil
}

func (s *ApprovalGroupService) GetApprovalGroup(getApprovalGroupQuery *query.GetApprovalGroupQuery) (*query.GetApprovalGroupQueryResult, error) {
	lg := getApprovalGroupQuery.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	user, err := s.userRepository.GetByID(getApprovalGroupQuery.Ctx, getApprovalGroupQuery.ExperimenterID)
	if err != nil {
		log.Errorf("Failed to get guardrails by id: %v", err)
		return nil, err
	}
	approvalGroup, err := s.approvalGroupRepository.GetApprovalGroup(getApprovalGroupQuery.Ctx, user.ID)
	if err != nil {
		log.Errorf("Error getting approval group: %s", err.Error())
		return nil, err
	}
	result := &query.GetApprovalGroupQueryResult{
		Result: mapper.NewApprovalGroupResultFromEntity(approvalGroup),
	}
	return result, nil
}

func (s *ApprovalGroupService) GetAllDecisions(getAllDecisionsQuery *query.GetAllDecisionsQuery) (*query.GetAllDecisionsQueryResult, error) {
	lg := getAllDecisionsQuery.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	if getAllDecisionsQuery.ExperimentID != uuid.Nil {
		_, err := s.experimentRepository.GetByID(getAllDecisionsQuery.Ctx, getAllDecisionsQuery.ExperimentID)
		if err != nil {
			log.Errorf("Failed to get guardrails by id: %v", err)
			return nil, err
		}
	}
	if getAllDecisionsQuery.ApproverID != uuid.Nil {
		_, err := s.userRepository.GetByID(getAllDecisionsQuery.Ctx, getAllDecisionsQuery.ApproverID)
		if err != nil {
			log.Errorf("Failed to get guardrails by id: %v", err)
			return nil, err
		}
	}
	if getAllDecisionsQuery.ExperimenterID != uuid.Nil {
		_, err := s.userRepository.GetByID(getAllDecisionsQuery.Ctx, getAllDecisionsQuery.ExperimenterID)
		if err != nil {
			log.Errorf("Failed to get guardrails by id: %v", err)
			return nil, err
		}
	}
	experimentApproves, err := s.approvalGroupRepository.GetAllDecisions(getAllDecisionsQuery.Ctx, getAllDecisionsQuery.ExperimentID, getAllDecisionsQuery.ApproverID, getAllDecisionsQuery.ExperimenterID, getAllDecisionsQuery.Version, getAllDecisionsQuery.Decision,
		entities.NewPaginationFilter(getAllDecisionsQuery.Size, getAllDecisionsQuery.Page))
	if err != nil {
		log.Errorf("Error getting all decisions: %s", err.Error())
		return nil, err
	}
	res := make([]*common.DecisionResult, 0, len(experimentApproves))
	for _, experimentApprove := range experimentApproves {
		res = append(res, mapper.NewDecisionResultFromEntity(&experimentApprove))
	}
	return &query.GetAllDecisionsQueryResult{
		Result: res,
	}, nil
}

func (s *ApprovalGroupService) RemoveApproversFromGroup(removeApproversCommand *command.RemoveApprovesFromGroupCommand) (*command.RemoveApprovesFromGroupCommandResult, error) {
	lg := removeApproversCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	experimenter, err := s.userRepository.GetByID(removeApproversCommand.Ctx, removeApproversCommand.ExperimenterID)
	if err != nil {
		log.Errorf("Failed to get guardrails by id: %v", err)
		return nil, err
	}
	err = s.approvalGroupRepository.RemoveApproversFromGroup(removeApproversCommand.Ctx, experimenter.ID, removeApproversCommand.Approvers)
	if err != nil {
		log.Errorf("Error removing approvers from group: %s", err.Error())
		return nil, err
	}
	approvalGroup, err := s.approvalGroupRepository.GetApprovalGroup(removeApproversCommand.Ctx, removeApproversCommand.ExperimenterID)
	if err != nil {
		log.Errorf("Error getting approval group: %s", err.Error())
		return nil, err
	}
	if approvalGroup == nil {
		return &command.RemoveApprovesFromGroupCommandResult{}, nil
	}
	return &command.RemoveApprovesFromGroupCommandResult{
		Result: mapper.NewApprovalGroupResultFromEntity(approvalGroup),
	}, nil
}

func (s *ApprovalGroupService) CreateDecision(createDecisionCommand *command.CreateDecisionCommand) (*command.CreateDecisionCommandResult, error) {
	lg := createDecisionCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	experiment, err := s.experimentRepository.GetByID(createDecisionCommand.Ctx, createDecisionCommand.ExperimentID)
	if err != nil {
		log.Errorf("Error getting experiment: %s", err.Error())
		return nil, err
	}
	if !experiment.Status.IsAllowedTransitionForApprover(createDecisionCommand.Decision) {
		log.Errorf("Error creating decision transition for: %s", createDecisionCommand.Decision)
		return nil, &entities.DomainError{
			Message: "Not allowed transition",
			Err:     entities.ErrForbidden,
		}
	}
	_, err = s.userRepository.GetByID(createDecisionCommand.Ctx, createDecisionCommand.ApproverID)
	if err != nil {
		log.Errorf("Error getting approver: %s", err.Error())
		return nil, err
	}
	log.Infof("Owner ID %v", experiment.OwnerID)
	approvalGroup, err := s.approvalGroupRepository.GetApprovalGroup(createDecisionCommand.Ctx, experiment.OwnerID)
	if err != nil && !errors.Is(err, entities.ErrNotFound) {
		log.Errorf("Error getting approval group: %s", err.Error())
		return nil, err
	}
	if approvalGroup == nil {
		approvalGroup = &entities.ApprovalGroup{
			ApprovalThreshold: 1,
		}
	}
	if approvalGroup.Approvers == nil {
		if createDecisionCommand.Role != entities.UserRoleAdmin {
			log.Errorf("Error creating decision role: %s", createDecisionCommand.Role)
			return nil, &entities.DomainError{
				Message: "Access denied for create decision",
				Err:     entities.ErrForbidden,
			}
		}
	}
	lim := approvalGroup.ApprovalThreshold
	off := 0
	decisions, err := s.approvalGroupRepository.GetAllDecisions(createDecisionCommand.Ctx, createDecisionCommand.ExperimentID, createDecisionCommand.ApproverID, experiment.OwnerID, experiment.Version, entities.StatusApproved,
		entities.NewPaginationFilter(&lim, &off))
	if err != nil {
		log.Errorf("Error getting decisions: %s", err.Error())
		return nil, err
	}
	if decisions == nil {
		decisions = make([]entities.ExperimentApprove, 0)
	}

	approvedCount := len(decisions)
	if createDecisionCommand.Decision == entities.StatusApproved {
		alreadyApproved := false
		for _, decision := range decisions {
			if decision.ApproverID == createDecisionCommand.ApproverID {
				alreadyApproved = true
			}
		}
		if !alreadyApproved {
			approvedCount++
		}
	}
	experimentApproval, err := entities.NewExperimentApprove(createDecisionCommand.ExperimentID, experiment.OwnerID, createDecisionCommand.ApproverID, experiment.Version, createDecisionCommand.Decision, experiment.Status, createDecisionCommand.Comment)
	if err != nil {
		log.Errorf("Error creating experiment approve: %s", err.Error())
		return nil, err
	}
	experimentSnapshot := *experiment
	if approvedCount >= approvalGroup.ApprovalThreshold {
		err = experiment.SetStatus(entities.StatusApproved)
		if err != nil {
			log.Errorf("Error setting status approve: %s", err.Error())
			return nil, err
		}
	} else {
		err = experiment.SetStatus(createDecisionCommand.Decision)
		if err != nil {
			log.Errorf("Error setting status approve: %s", err.Error())
			return nil, err
		}
	}
	err = s.approvalGroupRepository.CreateDecision(createDecisionCommand.Ctx, experimentApproval, experiment, &experimentSnapshot)
	if err != nil {
		log.Errorf("Error creating decision: %s", err.Error())
		return nil, err
	}

	result := &command.CreateDecisionCommandResult{
		Result: mapper.NewDecisionResultFromEntity(experimentApproval),
	}
	return result, nil
}

func (s *ApprovalGroupService) AddApproversToGroup(addApproversCommand *command.AddApproversToGroupCommand) (*command.AddApprovesToGroupCommandResult, error) {
	lg := addApproversCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	err := s.approvalGroupRepository.AddApproversToGroup(addApproversCommand.Ctx, addApproversCommand.ExperimenterID, addApproversCommand.Approvers)
	if err != nil {
		log.Errorf("Error adding approvers to group: %s", err.Error())
		return nil, err
	}
	approvalGroup, err := s.approvalGroupRepository.GetApprovalGroup(addApproversCommand.Ctx, addApproversCommand.ExperimenterID)
	if err != nil {
		log.Errorf("Error getting approval group: %s", err.Error())
		return nil, err
	}
	if approvalGroup == nil {
		log.Warnf("No approval group found")
		return &command.AddApprovesToGroupCommandResult{}, nil
	}
	return &command.AddApprovesToGroupCommandResult{
		Result: mapper.NewApprovalGroupResultFromEntity(approvalGroup),
	}, nil
}
