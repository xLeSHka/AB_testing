package services

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"backend/internal/application/command"
	"backend/internal/application/common"
	"backend/internal/application/interfaces"
	mapper "backend/internal/application/mappers"
	"backend/internal/application/query"
	"backend/internal/domain/entities"
	"backend/internal/domain/repositories"
	"backend/internal/infra/logger"
	"backend/internal/infra/metrics"
)

type RampService struct {
	cacheRepository     repositories.CacheRepository
	metricRepository    repositories.MetricRepository
	experimentRepo      repositories.ExperimentRepository
	experimentService   interfaces.ExperimentService
	clickhouseRepo      repositories.ClickhouseRepository
	rampPlanRepo        repositories.RampPlanRepository
	notificationService interfaces.NotificationService
	dqService           interfaces.DataQualityService
	logger              *logger.Logger
}

func NewRampService(
	cacheRepository repositories.CacheRepository,
	metricRepository repositories.MetricRepository,
	experimentRepo repositories.ExperimentRepository,
	clickhouseRepo repositories.ClickhouseRepository,
	experimentService interfaces.ExperimentService,
	rampPlanRepo repositories.RampPlanRepository,
	notificationService interfaces.NotificationService,
	dqService interfaces.DataQualityService,
	logger *logger.Logger,
) *RampService {
	return &RampService{
		cacheRepository:     cacheRepository,
		metricRepository:    metricRepository,
		experimentRepo:      experimentRepo,
		clickhouseRepo:      clickhouseRepo,
		experimentService:   experimentService,
		rampPlanRepo:        rampPlanRepo,
		notificationService: notificationService,
		dqService:           dqService,
		logger:              logger,
	}
}

func (s *RampService) CreateRampPlan(createRampPlanCommand *command.CreateRampPlanCommand) (*command.CreateRampPlanCommandResult, error) {
	lg := createRampPlanCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	experiment, err := s.experimentRepo.GetByID(context.Background(), createRampPlanCommand.ExperimentID)
	if err != nil {
		log.Errorf("failed to get experiment: %v", err)
		return nil, err
	}

	rampPlan, err := entities.NewRampPlan(experiment, createRampPlanCommand.Enabled, createRampPlanCommand.Stages, createRampPlanCommand.SafetyActions, createRampPlanCommand.MetricID, createRampPlanCommand.UserID, createRampPlanCommand.DataReqs)
	if err != nil {
		log.Errorf("failed to create ramp plan: %v", err)
		return nil, err
	}
	err = s.rampPlanRepo.Create(createRampPlanCommand.Ctx, rampPlan)
	if err != nil {
		log.Errorf("failed to create ramp plan: %v", err)
		return nil, err
	}
	return &command.CreateRampPlanCommandResult{
		Result: mapper.NewRampPlanFromEntity(rampPlan),
	}, nil
}

func (s *RampService) GetRampPlans(getQuery *query.GetRampPlansQuery) (*query.GetRampPlansQueryResult, error) {
	lg := getQuery.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	rampPlans, err := s.rampPlanRepo.GetPlans(getQuery.Ctx, getQuery.Enable, getQuery.Status, getQuery.ExperimentStatus)
	if err != nil {
		log.Errorf("failed to get ramp plans: %v", err)
		return nil, err
	}
	res := make([]*common.RampPlanResult, 0, len(rampPlans))
	for _, rampPlan := range rampPlans {
		res = append(res, mapper.NewRampPlanFromEntity(rampPlan))
	}
	return &query.GetRampPlansQueryResult{Result: res}, nil
}

func (s *RampService) GetRampPlanByExperimentID(getQuery *query.GetRampPlanByExperimentIDQuery) (*query.GetRampPlanByExperimentIDQueryResult, error) {
	lg := getQuery.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	experiment, err := s.experimentRepo.GetByID(context.Background(), getQuery.ExperimentID)
	if err != nil {
		log.Errorf("failed to get experiment: %v", err)
		return nil, err
	}
	rampPlan, err := s.rampPlanRepo.GetByExperimentID(context.Background(), experiment.ID)
	if err != nil {
		log.Errorf("failed to get ramp plan: %v", err)
		return nil, err
	}
	return &query.GetRampPlanByExperimentIDQueryResult{
		Result: mapper.NewRampPlanFromEntity(rampPlan),
	}, nil
}

func (s *RampService) GetRampDecisions(getQuery *query.GetRampPlanDecisionsQuery) (*query.GetRampPlanDecisionsQueryResult, error) {
	lg := getQuery.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	experiment, err := s.experimentRepo.GetByID(context.Background(), getQuery.ExperimentID)
	if err != nil {
		log.Errorf("failed to get experiment: %v", err)
		return nil, err
	}
	decisions, err := s.rampPlanRepo.GetDecisions(getQuery.Ctx, experiment.ID)
	if err != nil {
		log.Errorf("failed to get ramp decisions: %v", err)
		return nil, err
	}
	res := make([]*common.RampPlanDecisionResult, 0, len(decisions))
	for _, decision := range decisions {
		res = append(res, mapper.NewRampPlanDecisionFromEntity(decision))
	}
	return &query.GetRampPlanDecisionsQueryResult{
		Result: res,
	}, nil
}

func (s *RampService) UpdateRampPlanStatus(updateCommand *command.UpdateRampPlanStatusCommand) (*command.UpdateRampPlanStatusCommandResult, error) {
	lg := updateCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	plan, err := s.rampPlanRepo.GetByExperimentID(updateCommand.Ctx, updateCommand.ExperimentID)
	if err != nil {
		log.Errorf("failed to get ramp plan: %v", err)
		return nil, err
	}

	err = plan.UpdateEnabled(updateCommand.Enabled, updateCommand.Status)
	if err != nil {
		log.Errorf("failed to update ramp plan status: %v", err)
		return nil, err
	}
	var action, reason string
	if updateCommand.Enabled {
		action = string(updateCommand.Status)
		reason = "Manual active by operator"
	} else {
		action = string(updateCommand.Status)
		reason = fmt.Sprintf("Manual %s by operator", updateCommand.Status)
	}
	decision := entities.NewRampDecision(plan.ExperimentID, uuid.Nil, plan.CurrentStage, nil, action, reason, "manual", 0, &updateCommand.OperatorID)
	err = s.rampPlanRepo.RecordDecision(updateCommand.Ctx, decision)
	if err != nil {
		log.Errorf("failed to update ramp decision: %v", err)
		return nil, err
	}
	err = s.rampPlanRepo.UpdateRampPlanStatus(updateCommand.Ctx, plan)
	if err != nil {
		log.Errorf("failed to update ramp plan status: %v", err)
		return nil, err
	}
	return &command.UpdateRampPlanStatusCommandResult{
		Result: mapper.NewRampPlanFromEntity(plan),
	}, nil
}

func (s *RampService) UpdateRampPlan(updateCommand *command.UpdateRampPlanCommand) (*command.UpdateRampPlanCommandResult, error) {
	lg := updateCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	rampPlan, err := s.rampPlanRepo.GetByExperimentID(updateCommand.Ctx, updateCommand.ExperimentID)
	if err != nil {
		log.Errorf("failed to get ramp plan: %v", err)
		return nil, err
	}
	experiment, err := s.experimentRepo.GetByID(context.Background(), rampPlan.ExperimentID)
	if err != nil {
		log.Errorf("failed to get experiment: %v", err)
		return nil, err
	}

	err = rampPlan.UpdateRampPlan(experiment, updateCommand.Enabled, updateCommand.Status, updateCommand.Stages, updateCommand.SafetyActions, updateCommand.MetricID, updateCommand.DataReqs)
	if err != nil {
		log.Errorf("failed to update ramp plan: %v", err)
		return nil, err
	}
	err = s.rampPlanRepo.UpdateRampPlan(updateCommand.Ctx, rampPlan)
	if err != nil {
		log.Errorf("failed to create ramp plan: %v", err)
		return nil, err
	}
	return &command.UpdateRampPlanCommandResult{
		Result: mapper.NewRampPlanFromEntity(rampPlan),
	}, nil
}

func (s *RampService) OverrideStage(overrideCommand *command.OverrideStageCommand) (*command.OverrideStageCommandResult, error) {
	lg := overrideCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	plan, err := s.rampPlanRepo.GetByExperimentID(overrideCommand.Ctx, overrideCommand.ExperimentID)
	if err != nil {
		log.Errorf("failed to get ramp plan: %v", err)
		return nil, err
	}
	prev := *plan
	err = plan.UpdateStage(overrideCommand.TargetStage)
	if err != nil {
		log.Errorf("failed to update ramp plan: %v", err)
		return nil, err
	}

	experiment, err := s.experimentRepo.GetByID(overrideCommand.Ctx, overrideCommand.ExperimentID)
	if err != nil {
		log.Errorf("failed to get experiment: %v", err)
		return nil, err
	}
	_, err = s.experimentService.UpdateAudiencePercent(&command.UpdateAudiencePercentCommand{
		Ctx:          overrideCommand.Ctx,
		ExperimentID: experiment.ID,
		Percent:      plan.Stages[overrideCommand.TargetStage].TrafficPercent,
		Reason:       overrideCommand.Reason,
		ChangedBy:    plan.UserID,
	})
	if err != nil {
		log.Errorf("failed to update audience percent: %v", err)
		return nil, err
	}
	decision := entities.NewRampDecision(
		plan.ExperimentID,
		uuid.Nil,
		prev.CurrentStage,
		&plan.CurrentStage,
		"override",
		fmt.Sprintf("Manual stage override to %d: %s", overrideCommand.TargetStage, overrideCommand.Reason),
		"manual",
		0,
		&overrideCommand.OperatorID,
	)
	err = s.rampPlanRepo.RecordDecision(overrideCommand.Ctx, decision)
	if err != nil {
		log.Errorf("failed to update ramp decision: %v", err)
		return nil, err
	}
	if err := s.rampPlanRepo.UpdateCurrentStage(overrideCommand.Ctx, plan); err != nil {
		log.Errorf("failed to update ramp decision: %v", err)
		return nil, err
	}
	return &command.OverrideStageCommandResult{
		Result: mapper.NewRampPlanFromEntity(plan),
	}, nil
}

func (s *RampService) EvaluateRampStep(evaluateCommand *command.EvaluateRampStepCommand) (*command.EvaluateRampStepCommandResult, error) {
	plan := evaluateCommand.Plan
	ctx := evaluateCommand.Ctx
	if !plan.Enabled {
		return nil, nil
	}
	s.logger.Infof("[RAMP PLAN EVALUATING]")
	currentStage := plan.Stages[plan.CurrentStage]
	var minDuration time.Duration
	var elapsed time.Duration
	if plan.StageStartedAt != nil {
		s.logger.Infof("[RAMP PLAN EVALUATING] CHECK STARTED AT %v", plan.StageStartedAt)
		elapsed = time.Since(*plan.StageStartedAt)
		minDuration = time.Duration(currentStage.MinSeconds) * time.Second
		if elapsed < minDuration {
			s.logger.Infof("[RAMP PLAN EVALUATE] Ramp plan %s: stage %d — ещё %.1f cекунд до минимального времени",
				plan.ExperimentID, plan.CurrentStage, (minDuration - elapsed).Minutes())
			return nil, nil
		}
	}
	s.logger.Infof("[RAMP PLAN EVALUATE] STAGE 1")
	exp, err := s.experimentRepo.GetByID(ctx, plan.ExperimentID)
	if err != nil {
		s.logger.Errorf("[RAMP PLAN EVALUATE] failed to get experiment: %v", err)
		return nil, err
	}

	end := time.Now()
	start := end.Add(-time.Duration(plan.DataReqs.MinSecondsOnStage) * time.Second)

	distribution, err := s.clickhouseRepo.GetTrafficDistribution(ctx, exp.ID, start, end, "")
	if err != nil {
		s.logger.Errorf("[RAMP PLAN EVALUATE] failed to get ramp distribution: %v", err)
		return nil, err
	}
	s.logger.Infof("[RAMP PLAN EVALUATE] STAGE 2 %+v", distribution)
	var totalExposures int64
	for _, count := range distribution {
		totalExposures += count
	}
	if totalExposures < plan.DataReqs.MinExposuresTotal {
		s.logger.Debugf("[RAMP PLAN EVALUATE] Ramp %s: недостаточно экспозиций %d / %d",
			plan.ExperimentID, totalExposures, plan.DataReqs.MinExposuresTotal)
		return nil, nil
	}
	for variantName, count := range distribution {
		s.logger.Infof("[RAMP PLAN EVALUATING] VARIANT %s", variantName)
		if count < plan.DataReqs.MinExposuresPerVariant {
			s.logger.Debugf("[RAMP PLAN EVALUATE] Ramp %s: вариант %s — экспозиций %d / %d",
				plan.ExperimentID, variantName, count, plan.DataReqs.MinExposuresPerVariant)
			return nil, nil
		}
	}
	if plan.SafetyActions.OnDQFail != "" && s.dqService != nil {
		s.logger.Infof("[RAMP PLAN EVALUATING] DATA QUALITY")
		dqOk, dqReason := s.checkDQGate(ctx, exp, start, end)
		if !dqOk {
			s.logger.Warnf("[RAMP PLAN EVALUATE] Ramp %s: DQ gate failed: %s", plan.ExperimentID, dqReason)
			return nil, s.handleGateFailure(ctx, plan, exp,
				0, 0, plan.SafetyActions.OnDQFail, dqReason)
		}
	}
	s.logger.Infof("[RAMP PLAN EVALUATE] STAGE 3 ")
	var passed bool
	var metricValue float64
	for _, gate := range currentStage.Gates {
		passed, metricValue, err = s.checkGate(ctx, exp, plan.MetricID, gate, start, end)
		if err != nil {
			s.logger.Errorf("[RAMP PLAN EVALUATE] Ramp gate check error: %v", err)
			continue
		}
		if !passed {
			s.logger.Errorf("[RAMP PLAN EVALUATE] NOT PASSED")
			return nil, nil
		}
	}
	s.logger.Infof("[RAMP PLAN EVALUATE] STAGE 3 %v", metricValue)
	prevStage := plan.CurrentStage
	nextStage := plan.CurrentStage + 1
	if nextStage >= len(plan.Stages) {
		err := plan.UpdateEnabled(false, entities.RampPlanStatusCompleted)
		if err != nil {
			s.logger.Errorf("[RAMP PLAN EVALUATE] Ramp %s gate failure: action: %v", plan.ExperimentID, err)
			return nil, err
		}
		err = s.rampPlanRepo.UpdateRampPlanStatus(ctx, plan)
		if err != nil {
			s.logger.Errorf("[RAMP PLAN EVALUATE] Ramp %s gate failure: action: %v", plan.ExperimentID, err)
			return nil, err
		}
		decision := entities.NewRampDecision(plan.ExperimentID, plan.MetricID, plan.CurrentStage, nil, string(entities.RampPlanStatusCompleted), "All auto ramp stages are passed", "autopilot", metricValue, nil)
		err = s.rampPlanRepo.RecordDecision(ctx, decision)
		if err != nil {
			s.logger.Errorf("[RAMP PLAN EVALUATE] Ramp %s gate failure: action: %v", plan.ExperimentID, err)
			return nil, err
		}
		s.notifyRampAction(ctx, exp, entities.EventAutopilotAdvanced,
			"Ramp-план завершён: все ступени пройдены", "medium", map[string]interface{}{
				"final_traffic": plan.Stages[plan.CurrentStage].TrafficPercent,
			})
		return nil, nil
	}

	newTraffic := plan.Stages[nextStage].TrafficPercent
	s.logger.Infof("[RAMP PLAN EVALUATE] Ramp %s: продвижение ступень %d (%.0f%%) → %d (%.0f%%)",
		plan.ExperimentID,
		plan.CurrentStage, plan.Stages[plan.CurrentStage].TrafficPercent*100,
		nextStage, newTraffic*100,
	)
	err = plan.UpdateStage(nextStage)
	if err != nil {
		s.logger.Errorf("[RAMP PLAN EVALUATE] Ramp %s gate failure: %s, action: %s, error: %v", plan.ExperimentID, err)
		return nil, err
	}
	reason := fmt.Sprintf("Общее число показов: %d > %d, на каждый вариант > %d, время с начала %.1f > %.1f", totalExposures, plan.DataReqs.MinExposuresTotal, plan.DataReqs.MinExposuresPerVariant, elapsed.Minutes(), minDuration.Minutes())
	s.logger.Infof("[RAMP PLAN EVALUATE] STAGE 5")
	_, err = s.experimentService.UpdateAudiencePercent(&command.UpdateAudiencePercentCommand{
		Ctx:          ctx,
		ExperimentID: exp.ID,
		Percent:      newTraffic,
		Reason:       reason,
		ChangedBy:    plan.UserID,
	})
	if err != nil {
		s.logger.Errorf("[RAMP PLAN EVALUATE] Ramp %s gate failure: action: %v", plan.ExperimentID, err)
		decision := entities.NewRampDecision(plan.ExperimentID, plan.MetricID, prevStage, &nextStage, string(entities.RampPlanStatusFailed), "failed find free slot in layer", "autopilot", metricValue, nil)
		err = s.rampPlanRepo.RecordDecision(ctx, decision)
		if err != nil {
			s.logger.Errorf("Ramp %s gate failure: %s, action: %s, error: %v", plan.ExperimentID, err)
			return nil, err
		}
		s.notifyRampAction(ctx, exp, entities.EventAutopilotFailed,
			fmt.Sprintf("Автопилот: ошибка выделения места для эксперимента %s (слой %s)", exp.ID.String(), exp.LayerID),
			"critical", map[string]interface{}{
				"stage_from": plan.CurrentStage,
			})
		return nil, err
	}
	err = s.rampPlanRepo.UpdateCurrentStage(ctx, plan)
	if err != nil {
		s.logger.Errorf("[RAMP PLAN EVALUATE] Ramp %s gate failure: %s, action: %s, error: %v", plan.ExperimentID, err)
		return nil, err
	}
	s.logger.Infof("[RAMP PLAN EVALUATE] STAGE 6 NEW DECISION")
	decision := entities.NewRampDecision(plan.ExperimentID, plan.MetricID, prevStage, &nextStage, string(entities.RampPlanStatusStepped), reason, "autopilot", metricValue, nil)
	err = s.rampPlanRepo.RecordDecision(ctx, decision)
	if err != nil {
		s.logger.Errorf("[RAMP PLAN EVALUATE] Ramp %s gate failure: %s, action: %s, error: %v", plan.ExperimentID, err)
		return nil, err
	}
	metrics.RampAdvancesTotal.WithLabelValues(exp.ID.String()).Inc()
	metrics.RampCurrentStage.WithLabelValues(exp.ID.String()).Set(float64(plan.CurrentStage))
	metrics.RampCurrentTraffic.WithLabelValues(exp.ID.String()).Set(newTraffic)
	s.notifyRampAction(ctx, exp, entities.EventAutopilotAdvanced,
		fmt.Sprintf("Автопилот: переход на ступень %d (трафик %.0f%%)", nextStage, newTraffic*100),
		"low", map[string]interface{}{
			"stage_from":   plan.CurrentStage,
			"stage_to":     nextStage,
			"traffic_from": plan.Stages[plan.CurrentStage].TrafficPercent,
			"traffic_to":   newTraffic,
		})

	return &command.EvaluateRampStepCommandResult{
		Result: mapper.NewRampPlanFromEntity(plan),
	}, nil
}

func (s *RampService) checkGate(ctx context.Context, exp *entities.Experiment, metricID uuid.UUID, threshold float64, start, end time.Time) (bool, float64, error) {
	metric, err := s.metricRepository.GetByID(ctx, metricID, exp.ID)
	if err != nil {
		s.logger.Errorf("Ramp get metric error: %v", err)
		return false, 0, err
	}
	values, _, _, err := s.clickhouseRepo.GetMetricValue(ctx, exp.ID, *metric, start, end, "", "HOUR", 1)
	if err != nil {
		s.logger.Errorf("Ramp get metric value error: %v", err)
		return true, 0, fmt.Errorf("checkGate: %w", err)
	}

	for _, val := range values {
		switch metric.Type {
		case entities.MetricAverage, entities.MetricTypeRation, entities.MetricTypeCount:
			if val < threshold {
				return false, val, nil
			}
		case entities.MetricTypePercentile:
			if val > threshold {
				return false, val, nil
			}
		}
	}
	return true, 0, nil
}

func (s *RampService) handleGateFailure(
	ctx context.Context,
	plan *entities.RampPlan,
	exp *entities.Experiment,
	threshold,
	metricValue float64,
	action entities.GuardrailAction,
	reason string,
) error {
	if reason == "" {
		reason = fmt.Sprintf("Gate failed: metric value %.4g превышает threshold %.4g", metricValue, threshold)
	}

	prevStage := plan.CurrentStage

	switch action {
	case entities.StepBack:
		if plan.CurrentStage > 0 {
			prevStageIdx := plan.CurrentStage - 1
			newTraffic := plan.Stages[prevStageIdx].TrafficPercent
			err := plan.UpdateStage(prevStageIdx)
			if err != nil {
				s.logger.Errorf("Ramp %s gate failure: %s, action: %s, error: %v", plan.ExperimentID, reason, action, err)
				return err
			}
			_, err = s.experimentService.UpdateAudiencePercent(&command.UpdateAudiencePercentCommand{
				Ctx:          ctx,
				ExperimentID: exp.ID,
				Percent:      newTraffic,
				Reason:       reason,
				ChangedBy:    plan.UserID,
			})
			if err != nil {
				s.logger.Errorf("Ramp %s gate failure: %s, action: %s, error: %v", plan.ExperimentID, reason, action, err)
				return err
			}
			err = s.rampPlanRepo.UpdateCurrentStage(ctx, plan)
			if err != nil {
				s.logger.Errorf("Ramp %s gate failure: %s, action: %s, error: %v", plan.ExperimentID, reason, action, err)
				return err
			}
			decision := entities.NewRampDecision(plan.ExperimentID, uuid.Nil, prevStage, &prevStageIdx, string(entities.StepBack), reason, "autopilot", 0, nil)
			err = s.rampPlanRepo.RecordDecision(ctx, decision)
			if err != nil {
				s.logger.Errorf("Ramp %s gate failure: %s, action: %s, error: %v", plan.ExperimentID, reason, action, err)
				return err
			}
			metrics.RampStepBacksTotal.WithLabelValues(exp.ID.String()).Inc()
			metrics.RampCurrentStage.WithLabelValues(exp.ID.String()).Set(float64(prevStageIdx))
			metrics.RampCurrentTraffic.WithLabelValues(exp.ID.String()).Set(newTraffic)
			s.notifyRampAction(ctx, exp, entities.EventAutopilotStepBack,
				fmt.Sprintf("Автопилот: шаг назад ступень %d→%d (трафик %.0f%%→%.0f%%)",
					prevStage, prevStageIdx,
					plan.Stages[prevStage].TrafficPercent*100, newTraffic*100),
				"high", map[string]interface{}{
					"reason":       reason,
					"stage_from":   prevStage,
					"stage_to":     prevStageIdx,
					"traffic_from": plan.Stages[prevStage].TrafficPercent,
					"traffic_to":   newTraffic,
				})
			return nil
		}
		fallthrough
	case entities.Rollback:
		err := plan.UpdateEnabled(false, entities.RampPlanStatusRollback)
		if err != nil {
			s.logger.Errorf("Ramp %s gate failure: %s, action: %s, error: %v", plan.ExperimentID, reason, action, err)
			return err
		}
		err = s.rampPlanRepo.UpdateRampPlanStatus(ctx, plan)
		if err != nil {
			s.logger.Errorf("Ramp %s gate failure: %s, action: %s, error: %v", plan.ExperimentID, reason, action, err)
			return err
		}
		decision := entities.NewRampDecision(plan.ExperimentID, uuid.Nil, prevStage, nil, string(entities.Rollback), reason, "autopilot", 0, nil)
		err = s.rampPlanRepo.RecordDecision(ctx, decision)
		if err != nil {
			s.logger.Errorf("Ramp %s gate failure: %s, action: %s, error: %v", plan.ExperimentID, reason, action, err)
			return err
		}
		err = s.experimentRepo.RollbackToControl(ctx, exp, plan.UserID, reason)
		if err != nil {
			s.logger.Errorf("Ramp %s gate failure: %s, action: %s, error: %v", plan.ExperimentID, reason, action, err)
			return err
		}
		s.notifyRampAction(ctx, exp, entities.EventAutopilotRollback,
			"Автопилот: откат к контрольному варианту (gate failure)",
			"critical", map[string]interface{}{
				"reason":     reason,
				"stage_from": prevStage,
			})
		return nil
	default:
		err := plan.UpdateEnabled(false, entities.RampPlanStatusPaused)
		if err != nil {
			s.logger.Errorf("Ramp %s gate failure: %s, action: %s, error: %v", plan.ExperimentID, reason, action, err)
			return err
		}
		err = s.rampPlanRepo.UpdateRampPlanStatus(ctx, plan)
		if err != nil {
			s.logger.Errorf("Ramp %s gate failure: %s, action: %s, error: %v", plan.ExperimentID, reason, action, err)
			return err
		}
		decision := entities.NewRampDecision(plan.ExperimentID, uuid.Nil, prevStage, nil, string(entities.Pause), reason, "autopilot", 0, nil)
		err = s.rampPlanRepo.RecordDecision(ctx, decision)
		if err != nil {
			s.logger.Errorf("Ramp %s gate failure: %s, action: %s, error: %v", plan.ExperimentID, reason, action, err)
			return err
		}
		_, err = s.experimentService.UpdateExperimentStatus(&command.UpdateExperimentStatusCommand{
			Ctx: ctx, ChangedBy: exp.ID, ID: exp.ID, Status: entities.StatusPaused, Reason: reason,
		})
		if err != nil {
			s.logger.Errorf("Ramp %s gate failure: %s, action: %s, error: %v", plan.ExperimentID, reason, action, err)
			return err
		}
		s.notifyRampAction(ctx, exp, entities.EventAutopilotPaused,
			"Автопилот: откат к контрольному варианту (gate failure)",
			"critical", map[string]interface{}{
				"reason":     reason,
				"stage_from": prevStage,
			})
		return nil
	}
}

func (s *RampService) notifyRampAction(
	ctx context.Context,
	exp *entities.Experiment,
	event entities.NotificationEvent,
	message, severity string,
	details map[string]interface{},
) {
	if err := s.notificationService.SendNotification(&command.SendNotificationCommand{
		Ctx:            ctx,
		ExperimentID:   exp.ID,
		ExperimentName: exp.Name,
		Event:          event,
		Severity:       severity,
		Message:        message,
		Details:        details,
		Timestamp:      time.Now(),
	}); err != nil {
		s.logger.Errorf("RampService: failed to send notification %s exp=%s: %v",
			event, exp.ID, err)
	}
}

func (s *RampService) checkDQGate(
	ctx context.Context,
	exp *entities.Experiment,
	start, end time.Time,
) (bool, string) {
	dq, err := s.dqService.GetDataQuality(&query.GetDataQualityQuery{
		Ctx: ctx, ExperimentID: exp.ID, Start: start, End: end,
	})
	if err != nil {
		s.logger.Warnf("Ramp DQ gate: failed to get DQ metrics for exp=%s: %v (skipping)", exp.ID, err)
		return true, ""
	}

	if dq.Result.TotalEvents > 30 {
		rejRate := float64(dq.Result.RejectedEvents) / float64(dq.Result.TotalEvents)
		if rejRate > 0.20 {
			return false, fmt.Sprintf(
				"DQ: rejection rate=%.1f%% > 20%% — события не доходят, данные ненадёжны", rejRate*100,
			)
		}
	}

	if dq.Result.AcceptedEvents > 30 && dq.Result.AttributionRate < 0.50 {
		return false, fmt.Sprintf(
			"DQ: attribution rate=%.1f%% < 50%% — большинство событий не привязано к экспозиции", dq.Result.AttributionRate*100,
		)
	}

	if dq.Result.SRMChiSquare > 10.75 && dq.Result.AcceptedEvents > 1000 {
		return false, fmt.Sprintf(
			"DQ: SRM critical — chi-square=%.2f > 10.83 (p<0.001), трафик перекошен, результаты недостоверны",
			dq.Result.SRMChiSquare,
		)
	}

	return true, ""
}
