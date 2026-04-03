package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"backend/internal/application/command"
	"backend/internal/application/common"
	"backend/internal/application/interfaces"
	mapper "backend/internal/application/mappers"
	"backend/internal/application/query"
	"backend/internal/domain/entities"
	"backend/internal/domain/repositories"
	"backend/internal/infra/logger"
	"backend/pkg/dsl"
	"backend/pkg/hasher"
)

type ExperimentService struct {
	experimentRepository repositories.ExperimentRepository
	featureRepository    repositories.FeatureRepository
	learningService      interfaces.LearningService
	cache                repositories.CacheRepository
	Hasher               *hasher.Hasher
	logger               *logger.Logger
}

func NewExperimentService(experimentRepository repositories.ExperimentRepository, learningService interfaces.LearningService, logger *logger.Logger, featureRepository repositories.FeatureRepository, cache repositories.CacheRepository, hasher *hasher.Hasher) *ExperimentService {
	return &ExperimentService{
		experimentRepository: experimentRepository,
		cache:                cache,
		logger:               logger,
		featureRepository:    featureRepository,
		learningService:      learningService,
		Hasher:               hasher,
	}
}

func (s *ExperimentService) GetRuntimeDecide(getRuntimeDecideQuery *query.GetRuntimeDecideQuery) (*query.GetRuntimeDecideResult, error) {
	lg := getRuntimeDecideQuery.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	var isGlobalHoldout bool
	if s.Hasher.IsSubjectGlobalHoldout(getRuntimeDecideQuery.SubjectID) {
		isGlobalHoldout = true
	}
	allowedFields, err := s.experimentRepository.GetAllTargetingFields(getRuntimeDecideQuery.Ctx)
	if err != nil {
		log.Error("Failed to get targeting fields", "error", err)
		var domainError *entities.DomainError
		if errors.As(err, &domainError) {
			if !errors.Is(domainError, entities.ErrNotFound) {
				return nil, domainError
			}
		} else {
			return nil, &entities.DomainError{
				Message: err.Error(),
				Err:     err,
			}
		}
	}
	dslAllowed := &dsl.TargetingField{
		Fields: make(map[string]dsl.FieldType),
	}
	for k, v := range allowedFields.Fields {
		dslAllowed.Fields[k] = dsl.FieldType(v)
	}
	userCtx, err := dsl.MapToTransaction(getRuntimeDecideQuery.TargetingField, dslAllowed)
	if err != nil {
		log.Error("Failed to map targeting fields to context", "error", err)
		return nil, &entities.DomainError{
			Message: err.Error(),
			Err:     err,
		}
	}
	res := make([]*common.RuntimeDecideResult, 0)
	for _, flag := range getRuntimeDecideQuery.Flags {
		feature, err := s.cache.GetFeature(getRuntimeDecideQuery.Ctx, flag)
		if err != nil {
			log.Error("Failed to get feature", "error", err)
			var domainError *entities.DomainError
			if errors.As(err, &domainError) {
				if !errors.Is(domainError, entities.ErrNotFound) {
					return nil, domainError
				}
			} else {
				return nil, &entities.DomainError{
					Message: err.Error(),
					Err:     err,
				}
			}
		}
		experiment, err := s.cache.GetActiveExperiment(getRuntimeDecideQuery.Ctx, flag)
		if err != nil {
			log.Error("Failed to get experiment", "error", err)
			var domainError *entities.DomainError
			if errors.As(err, &domainError) {
				if !errors.Is(domainError, entities.ErrNotFound) {
					return nil, domainError
				}
			} else {
				return nil, &entities.DomainError{
					Message: err.Error(),
					Err:     err,
				}
			}
		}
		if feature == nil {
			log.Debug("Feature is nil", "flag", flag)
			return nil, &entities.DomainError{
				Message: "feature is nil",
				Err:     entities.ErrNotFound,
			}
		}
		if experiment == nil {
			res = append(res, &common.RuntimeDecideResult{
				Value:    feature.DefaultValue,
				DecideID: fmt.Sprintf("%v:%v:%v", uuid.Nil, "default", getRuntimeDecideQuery.SubjectID),
			})
			continue
		}
		if isGlobalHoldout {
			res = append(res, &common.RuntimeDecideResult{
				Value:    feature.DefaultValue,
				DecideID: fmt.Sprintf("%v:%v:%v", experiment.ID, "default", getRuntimeDecideQuery.SubjectID),
			})
			continue
		}
		if experiment.TargetingRules != "" {

			targeting, err := dsl.Parse(experiment.TargetingRules, dslAllowed)
			if err != nil {
				log.Error("Failed to parse targeting rules", "error", err)
				return nil, &entities.DomainError{
					Message: err.Error(),
					Err:     err,
				}
			}
			if !targeting.Eval(userCtx) {
				res = append(res, &common.RuntimeDecideResult{
					Value:    feature.DefaultValue,
					DecideID: fmt.Sprintf("%v:%v:%v", experiment.ID, "default", getRuntimeDecideQuery.SubjectID),
				})
				continue
			}
		}
		variant, err := s.Hasher.GetVariant(getRuntimeDecideQuery.SubjectID, experiment)
		if err != nil {
			log.Error("Failed to get variant", "error", err)
			return nil, &entities.DomainError{
				Message: err.Error(),
				Err:     err,
			}
		}
		newDecide := &common.RuntimeDecideResult{
			Value:    feature.DefaultValue,
			DecideID: fmt.Sprintf("%v:%v:%v", experiment.ID, "default", getRuntimeDecideQuery.SubjectID),
		}
		if variant != nil {
			newDecide.Value = variant.Value
			newDecide.ExperimentID = &experiment.ID
			newDecide.Variant = &variant.Name
			newDecide.DecideID = fmt.Sprintf("%v:%v:%v", experiment.ID, variant.Name, getRuntimeDecideQuery.SubjectID)
		}
		res = append(res, newDecide)
	}
	return &query.GetRuntimeDecideResult{
		Results: res,
	}, nil
}

func (s *ExperimentService) FindFreeSlot(ctx context.Context, layerID string, id uuid.UUID, widthPercent int) (int, int, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	if widthPercent <= 0 || widthPercent > 10000 {
		log.Errorf("invalid width percent value: %v", widthPercent)
		return 0, 0, &entities.DomainError{
			Message: "invalid width value",
			Err:     entities.ErrInvalidValue,
		}
	}
	rows, err := s.experimentRepository.GetLayerSegments(ctx, layerID, id)
	if err != nil {
		log.Error("Failed to get layer segments", "error", err)
		return 0, 0, err
	}
	type Segment struct {
		Start int
		End   int
	}
	var busy []Segment
	for _, r := range rows {
		//nolint:gosec
		busy = append(busy, Segment{Start: int(r.LayerStart.Int32), End: int(r.LayerEnd.Int32)})
	}
	currentPos := 0
	for _, segment := range busy {
		gap := segment.Start - currentPos

		if gap >= widthPercent {
			return currentPos, currentPos + widthPercent, nil
		}

		if segment.End > currentPos {
			currentPos = segment.End
		}
	}
	if 10000-currentPos >= widthPercent {
		return currentPos, currentPos + widthPercent, nil
	}

	return 0, 0, &entities.DomainError{
		Message: fmt.Sprintf("not enough free space in this layer %v", layerID),
		Err:     entities.ErrInvalidValue,
	}
}

func (s *ExperimentService) CreateExperiment(experimentCommand *command.CreateExperimentCommand) (*command.CreateExperimentCommandResult, error) {
	lg := experimentCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	feature, err := s.featureRepository.GetByKey(experimentCommand.Ctx, experimentCommand.FlagKey)
	if err != nil {
		log.Error("Failed to get feature", "error", err)
		return nil, err
	}
	targetingFields, err := s.experimentRepository.GetAllTargetingFields(experimentCommand.Ctx)
	if err != nil {
		log.Error("Failed to get targeting fields", "error", err)
		return nil, err
	}
	log.Infof("Targeting fields: %v", targetingFields)
	layerStart, layerEnd := 0, 0
	if experimentCommand.LayerID != "" && experimentCommand.LayerAllocPercent > 0 {
		start, end, err := s.FindFreeSlot(experimentCommand.Ctx, experimentCommand.LayerID, uuid.Nil, experimentCommand.LayerAllocPercent)
		if err != nil {
			log.Error("Failed to find free slot for layer", "error", err)
			return nil, err
		}
		layerStart = start
		layerEnd = end
	}
	experiment, err := entities.NewExperiment(
		experimentCommand.OwnerID,
		feature,
		experimentCommand.Name,
		experimentCommand.Targeting,
		experimentCommand.LayerID,
		layerStart,
		layerEnd,
		experimentCommand.Description,
		experimentCommand.Salt,
		experimentCommand.AudiencePercent,
		experimentCommand.Variants,
		targetingFields,
	)
	if err != nil {
		log.Error("Failed to create experiment", "error", err)
		return nil, err
	}
	err = s.experimentRepository.Create(experimentCommand.Ctx, experiment)
	if err != nil {
		log.Error("Failed to create experiment", "error", err)
		return nil, err
	}
	log.Infof("Experiment created: %v", experiment)
	result := &command.CreateExperimentCommandResult{
		Result: mapper.NewExperimentResultFromEntity(experiment),
	}
	return result, nil
}

func (s *ExperimentService) UpdateExperiment(experimentCommand *command.UpdateExperimentCommand) (*command.UpdateExperimentCommandResult, error) {
	lg := experimentCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	experiment, err := s.experimentRepository.GetByID(experimentCommand.Ctx, experimentCommand.ID)
	if err != nil {
		log.Error("Failed to get experiment", "error", err)
		return nil, err
	}
	targetingFields, err := s.experimentRepository.GetAllTargetingFields(experimentCommand.Ctx)
	if err != nil {
		log.Error("Failed to get targeting fields", "error", err)
		return nil, err
	}
	flag, err := s.featureRepository.GetByKey(experimentCommand.Ctx, experiment.FlagKey)
	if err != nil {
		log.Error("Failed to get flag", "error", err)
		return nil, err
	}
	var layerStart, layerEnd *int
	if experimentCommand.LayerID != nil && experimentCommand.LayerAllocPercent != nil {
		start, end, err := s.FindFreeSlot(experimentCommand.Ctx, *experimentCommand.LayerID, experiment.ID, *experimentCommand.LayerAllocPercent)
		if err != nil {
			log.Error("Failed to find free slot for layer", "error", err)
			return nil, err
		}
		layerStart = &start
		layerEnd = &end
	}
	oldExperiment := *experiment
	if experimentCommand.Variants != nil || experimentCommand.Targeting != nil || experimentCommand.AudiencePercent != nil || experimentCommand.LayerAllocPercent != nil || experimentCommand.LayerID != nil {
		if err := experiment.UpdateExperiment(
			flag,
			experimentCommand.Targeting,
			experimentCommand.LayerID,
			layerStart,
			layerEnd,
			experimentCommand.AudiencePercent,
			experimentCommand.Variants,
			targetingFields,
		); err != nil {
			log.Error("Failed to update experiment", "error", err)
			return nil, err
		}
	}
	if experimentCommand.Name != "" {
		experiment.ChangeName(experimentCommand.Name)
	}
	if experimentCommand.Description != "" {
		experiment.ChangeDescription(experimentCommand.Description)
	}
	err = s.experimentRepository.Update(experimentCommand.Ctx, experiment, &oldExperiment, experimentCommand.ChangedBy, "Update experiment")
	if err != nil {
		log.Error("Failed to update experiment", "error", err)
		return nil, err
	}
	result := &command.UpdateExperimentCommandResult{
		Result: mapper.NewExperimentResultFromEntity(experiment),
	}
	return result, nil
}

func (s *ExperimentService) UpdateAudiencePercent(updateAudiencePercentCommand *command.UpdateAudiencePercentCommand) (*command.UpdateAudiencePercentCommandResult, error) {
	lg := updateAudiencePercentCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	pct := int(updateAudiencePercentCommand.Percent * 10000)
	experiment, err := s.experimentRepository.GetByID(updateAudiencePercentCommand.Ctx, updateAudiencePercentCommand.ExperimentID)
	if err != nil {
		log.Error("Failed to get experiment", "error", err)
		return nil, err
	}
	flag, err := s.featureRepository.GetByKey(updateAudiencePercentCommand.Ctx, experiment.FlagKey)
	if err != nil {
		log.Error("Failed to get flag", "error", err)
		return nil, err
	}
	scale := float64(pct) / float64(experiment.AudiencePct)
	var layerStart, layerEnd *int
	oldExperiment := *experiment
	newAudiencePct := pct
	for i := range experiment.Variants {
		experiment.Variants[i].Weight = int(float64(experiment.Variants[i].Weight) * scale)
	}

	if err := experiment.UpdateAudiencePct(
		flag,
		&experiment.LayerID,
		layerStart,
		layerEnd,
		&newAudiencePct,
		experiment.Variants,
	); err != nil {
		log.Error("Failed to update experiment", "error", err)
		return nil, err
	}

	err = s.experimentRepository.Update(updateAudiencePercentCommand.Ctx, experiment, &oldExperiment, updateAudiencePercentCommand.ChangedBy, updateAudiencePercentCommand.Reason)
	if err != nil {
		log.Error("Failed to update experiment", "error", err)
		return nil, err
	}
	result := &command.UpdateAudiencePercentCommandResult{
		Result: mapper.NewExperimentResultFromEntity(experiment),
	}
	return result, nil
}

func (s *ExperimentService) UpdateExperimentSalt(experimentCommand *command.UpdateExperimentSaltCommand) (*command.UpdateExperimentSaltCommandResult, error) {
	lg := experimentCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	experiment, err := s.experimentRepository.GetByID(experimentCommand.Ctx, experimentCommand.ID)
	if err != nil {
		log.Error("Failed to get experiment", "error", err)
		return nil, err
	}
	oldExperiment := *experiment
	if err := experiment.UpdateSalt(
		experimentCommand.Salt,
	); err != nil {
		log.Error("Failed to update experiment", "error", err)
		return nil, err
	}
	err = s.experimentRepository.Update(experimentCommand.Ctx, experiment, &oldExperiment, experimentCommand.ChangedBy, "Update experiment salt")
	if err != nil {
		log.Error("Failed to update experiment", "error", err)
		return nil, err
	}
	result := &command.UpdateExperimentSaltCommandResult{
		Result: mapper.NewExperimentResultFromEntity(experiment),
	}
	return result, nil
}

func (s *ExperimentService) UpdateExperimentStatus(experimentCommand *command.UpdateExperimentStatusCommand) (*command.UpdateExperimentStatusCommandResult, error) {
	lg := experimentCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	experiment, err := s.experimentRepository.GetByID(experimentCommand.Ctx, experimentCommand.ID)
	if err != nil {
		log.Error("Failed to get experiment", "error", err)
		return nil, err
	}
	oldExperiment := *experiment
	if experimentCommand.Status == entities.StatusArchived {
		_, err = s.learningService.GetByExperimentID(&query.GetLearningByIDQuery{Ctx: experimentCommand.Ctx, ID: experiment.ID})
		if err != nil {
			log.Error("Failed to get experiment", "error", err)
			return nil, err
		}
	}
	if err := experiment.SetStatus(experimentCommand.Status); err != nil {
		log.Error("Failed to update experiment", "error", err)
		return nil, err
	}
	err = s.experimentRepository.Update(experimentCommand.Ctx, experiment, &oldExperiment, experimentCommand.ChangedBy, experimentCommand.Reason)
	if err != nil {
		log.Error("Failed to update experiment", "error", err)
		return nil, err
	}
	result := &command.UpdateExperimentStatusCommandResult{
		Result: mapper.NewExperimentResultFromEntity(experiment),
	}
	return result, nil
}

func (s *ExperimentService) GetExperimentById(experimentQuery *query.GetExperimentByIDQuery) (*query.GetExperimentByIDQueryResult, error) {
	lg := experimentQuery.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	experiment, err := s.experimentRepository.GetByID(experimentQuery.Ctx, experimentQuery.ID)
	if err != nil {
		log.Error("Failed to get experiment", "error", err)
		return nil, err
	}
	log.Infof("%v", experiment)
	result := &query.GetExperimentByIDQueryResult{
		Result: mapper.NewExperimentResultFromEntity(experiment),
	}
	return result, nil
}

func (s *ExperimentService) GetAllExperiments(experimentQuery *query.GetAllExperimentsQuery) (*query.GetAllExperimentsQueryResult, error) {
	lg := experimentQuery.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	if experimentQuery.Status != "" {
		if _, ok := entities.Transitions[entities.Status(experimentQuery.Status)]; !ok {
			log.Error("Failed to get experiment status", "status", experimentQuery.Status)
			return nil, &entities.DomainError{
				Message: "Status not found",
				Err:     entities.ErrInvalidValue,
			}
		}
	}
	experiments, err := s.experimentRepository.GetAll(experimentQuery.Ctx,
		entities.NewPaginationFilter(experimentQuery.Size, experimentQuery.Page), experimentQuery.Status,
	)
	if err != nil {
		log.Error("Failed to get experiments", "error", err)
		return nil, err
	}
	total, err := s.experimentRepository.GetTotal(experimentQuery.Ctx)
	if err != nil {
		log.Error("Failed to get total", "error", err)
		return nil, err
	}
	results := make([]*common.ExperimentResult, 0, len(experiments))
	for _, experiment := range experiments {
		results = append(results, mapper.NewExperimentResultFromEntity(experiment))
	}
	result := &query.GetAllExperimentsQueryResult{
		Result: results,
		Total:  total,
	}
	return result, nil
}

func (s *ExperimentService) AddTargetingField(targetingFieldCommand *command.AddTargetingFieldCommand) (*command.AddTargetingFieldCommandResult, error) {
	lg := targetingFieldCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	err := s.experimentRepository.AddTargetingField(targetingFieldCommand.Ctx, targetingFieldCommand.TargetingField)
	if err != nil {
		log.Error("Failed to add targeting field", "error", err)
		return nil, err
	}
	fields, err := s.experimentRepository.GetAllTargetingFields(targetingFieldCommand.Ctx)
	if err != nil {
		log.Error("Failed to get all targeting fields", "error", err)
		return nil, err
	}

	return &command.AddTargetingFieldCommandResult{
		Results: mapper.NewTargetingFieldsResultFromEntity(fields),
	}, nil
}

func (s *ExperimentService) RemoveTargetingField(targetingFieldCommand *command.RemoveTargetingFieldCommand) (*command.RemoveTargetingFieldCommandResult, error) {
	lg := targetingFieldCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	err := s.experimentRepository.RemoveTargetingField(targetingFieldCommand.Ctx, targetingFieldCommand.TargetingField)
	if err != nil {
		log.Error("Failed to remove targeting field", "error", err)
		return nil, err
	}
	fields, err := s.experimentRepository.GetAllTargetingFields(targetingFieldCommand.Ctx)
	if err != nil {
		log.Error("Failed to get all targeting fields", "error", err)
		return nil, err
	}

	return &command.RemoveTargetingFieldCommandResult{
		Results: mapper.NewTargetingFieldsResultFromEntity(fields),
	}, nil
}

func (s *ExperimentService) GetAllExperimentVersions(experimentVersionCommand *query.GetAllExperimentVersionsQuery) (*query.GetAllExperimentVersionsQueryResult, error) {
	lg := experimentVersionCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	experiment, err := s.experimentRepository.GetByID(experimentVersionCommand.Ctx, experimentVersionCommand.ExperimentID)
	if err != nil {
		log.Errorf("Failed to get guardrails by id: %v", err)
		return nil, err
	}
	versions, err := s.experimentRepository.GetAllExperimentVersions(experimentVersionCommand.Ctx, experiment.ID, experimentVersionCommand.ChangedBy)
	if err != nil {
		log.Error("Failed to get all experiment versions", "error", err)
		if errors.Is(err, sql.ErrNoRows) {
			return &query.GetAllExperimentVersionsQueryResult{}, nil
		}
		return nil, err
	}
	results := make([]*common.ExperimentVersionResult, 0, len(versions))
	for _, version := range versions {
		results = append(results, mapper.NewExperimentVersionResultFromEntity(version))
	}
	result := &query.GetAllExperimentVersionsQueryResult{
		Results: results,
	}
	return result, nil
}

func (s *ExperimentService) GetExperimentVersionById(experimentVersionCommand *query.GetExperimentVersionByIdQuery) (*query.GetExperimentVersionByIdQueryResult, error) {
	lg := experimentVersionCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	version, err := s.experimentRepository.GetExperimentVersion(experimentVersionCommand.Ctx, experimentVersionCommand.ID, experimentVersionCommand.ExperimentID)
	if err != nil {
		log.Errorf("failed to get experiment version by id %s", experimentVersionCommand.ID)
		return nil, err
	}
	return &query.GetExperimentVersionByIdQueryResult{
		Result: mapper.NewExperimentVersionResultFromEntity(version),
	}, nil
}

func (s *ExperimentService) GetTargetingFields(ctx context.Context) (*query.GetTargetingFieldsQueryResult, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}

	targetingFields, err := s.experimentRepository.GetAllTargetingFields(ctx)
	if err != nil {
		log.Errorf("GetTargetingFields error: %s", err.Error())
		if errors.Is(err, sql.ErrNoRows) {
			return &query.GetTargetingFieldsQueryResult{}, nil
		}
		return nil, err
	}
	return &query.GetTargetingFieldsQueryResult{
		Results: mapper.NewTargetingFieldsResultFromEntity(targetingFields),
	}, nil
}
