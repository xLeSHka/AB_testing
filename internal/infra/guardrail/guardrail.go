package guardrail

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/fx"

	"backend/internal/application/command"
	"backend/internal/application/interfaces"
	"backend/internal/domain/entities"
	"backend/internal/domain/repositories"
	"backend/internal/infra/config"
	"backend/internal/infra/logger"
	"backend/internal/infra/metrics"
)

type GuardrailWorker struct {
	experimentRepo      repositories.ExperimentRepository
	experimentService   interfaces.ExperimentService
	chRepo              repositories.ClickhouseRepository
	guardrailRepo       repositories.GuardrailRepository
	rampPlanRepo        repositories.RampPlanRepository
	notificationService interfaces.NotificationService
	cacheRepo           repositories.CacheRepository
	logger              *logger.Logger
	stop                chan struct{}
	duration            time.Duration
}

func NewGuardrailWorker(
	experimentRepo repositories.ExperimentRepository,
	chRepo repositories.ClickhouseRepository,
	cacheRepo repositories.CacheRepository,
	guardrailRepo repositories.GuardrailRepository,
	rampPlanRepo repositories.RampPlanRepository,
	notificationService interfaces.NotificationService,
	experimentService interfaces.ExperimentService,
	logger *logger.Logger,
	cfg *config.Config,
	lc fx.Lifecycle,
) *GuardrailWorker {
	gw := &GuardrailWorker{
		experimentRepo:      experimentRepo,
		guardrailRepo:       guardrailRepo,
		cacheRepo:           cacheRepo,
		rampPlanRepo:        rampPlanRepo,
		notificationService: notificationService,
		experimentService:   experimentService,
		chRepo:              chRepo,
		logger:              logger,
		stop:                make(chan struct{}),
		duration:            cfg.GuardRailDuration,
	}
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if cfg.IsControl {
				go gw.Start(ctx)
				gw.logger.Info(ctx, "Guardrail started")
			}
			return nil
		},
		OnStop: func(ctx context.Context) error {
			gw.stop <- struct{}{}
			return nil
		},
	})
	return gw
}

func (w *GuardrailWorker) Start(ctx context.Context) {
	ticker := time.NewTicker(w.duration)
	defer ticker.Stop()
	for {
		select {
		case <-w.stop:
			w.logger.Info(ctx, "Guardrail stopped")
			return
		case <-ticker.C:
			w.checkGuardrails(context.Background())
		}
	}
}

func (w *GuardrailWorker) checkGuardrails(ctx context.Context) {
	w.logger.Infof("checking guardrails")
	experiments, err := w.experimentRepo.GetActiveWithGuardrails(ctx)
	if err != nil {
		w.logger.Errorf("Failed to get active experiments with guardrails: %v", err)
		return
	}

	for _, exp := range experiments {
		for _, g := range exp.Guardrails {
			if err := w.checkSingleGuardrail(ctx, exp, g); err != nil {
				w.logger.Errorf("Failed to check guardrail %s for experiment %s: %v",
					g.ID, exp.ID, err)
			}
		}
	}
}

func (w *GuardrailWorker) checkSingleGuardrail(ctx context.Context, exp *entities.Experiment, g *entities.Guardrail) error {
	now := time.Now()
	start := now.Add(-time.Duration(g.WindowSeconds) * time.Second)
	w.logger.Infof("[GUARDRAIL] check single guardrail %s for experiment %s", g.ID, exp.ID)
	values, _, _, err := w.chRepo.GetMetricValue(ctx, exp.ID, *g.Metric, start, now, "", "HOUR", 1)
	if err != nil {
		w.logger.Errorf("[GUARDRAIL] failed to get metric values: %w", err)
		return fmt.Errorf("[GUARDRAIL] failed to get metric values: %w", err)
	}
	w.logger.Infof("[GUARDRAIL] check single guardrail %v", values)
	metrics.ExperimentMetricLastUpdated.WithLabelValues(exp.ID.String(), g.MetricID.String()).Set(float64(time.Now().Unix()))
	for variant, val := range values {
		w.logger.Infof("[GUARDRAIL] get variant stats")
		users, _, err := w.chRepo.GetVariantStats(ctx, exp.ID, variant, start, now)
		if err != nil {
			w.logger.Errorf("[GUARDRAIL] Failed to get variant stats: %v", err)
			return fmt.Errorf("[GUARDRAIL] failed to get variant stats: %w", err)
		}
		w.logger.Infof("[GUARDRAIL] got variant stats %v", users)
		metrics.ExperimentUsersTotal.WithLabelValues(exp.ID.String(), variant).Set(float64(users))
		metrics.GuardrailChecksTotal.WithLabelValues(exp.ID.String()).Inc()

		metrics.ExperimentMetricValue.WithLabelValues(exp.ID.String(), exp.Name, g.MetricID.String(), g.Metric.Name, string(g.Metric.Type), variant).Set(val)
		triggered := false
		switch g.Direction {
		case entities.GuardrailDirectionAbove:
			triggered = val > g.Threshold

		case entities.GuardrailDirectionBelow:
			triggered = val < g.Threshold
		}
		w.logger.Infof("[GUARDRAIL] result %v val: %.2f %s treshold %.2f", triggered, val, g.Direction, g.Threshold)
		if triggered {
			w.logger.Warnf("[GUARDRAIL] Guardrail: Exp %s, Variant %s, Metric %s, Value %f %s Threshold %f",
				exp.ID, variant, g.Metric.Name, val, g.Direction, g.Threshold)
			metrics.GuardrailTriggeredTotal.WithLabelValues(exp.ID.String(), string(g.Action)).Inc()
			incident := &entities.GuardrailIncident{
				ID:            uuid.New(),
				ExperimentID:  exp.ID,
				GuardrailID:   g.ID,
				MetricID:      g.MetricID,
				TriggeredAt:   now,
				MetricValue:   val,
				Threshold:     g.Threshold,
				Action:        g.Action,
				WindowSeconds: g.WindowSeconds,
				VariantName:   variant,
			}

			if err := w.guardrailRepo.RecordIncident(ctx, incident); err != nil {
				w.logger.Errorf("[GUARDRAIL] Failed to record incident: %v", err)
			}

			if err := w.executeAutopilotAction(ctx, exp, g, val, variant); err != nil {
				w.logger.Errorf("[GUARDRAIL] GuardrailWorker: failed to execute action for guardrail %s: %v", g.ID, err)
			}
		}
	}

	return nil
}

func (w *GuardrailWorker) executeAutopilotAction(
	ctx context.Context,
	exp *entities.Experiment,
	g *entities.Guardrail,
	metricValue float64,
	variant string,
) error {
	action := g.Action
	var rampPlan *entities.RampPlan

	plan, err := w.rampPlanRepo.GetByExperimentID(ctx, exp.ID)
	if err != nil {
		w.logger.Errorf("[GUARDRAIL] Failed to get ramp plan: %v", err)
	}
	if err == nil && plan != nil && plan.Enabled {
		rampPlan = plan
		action = plan.SafetyActions.OnGuardrailFail
	}
	reason := fmt.Sprintf(
		"Guardrail сработал: метрика «%s» = %.4g превысила порог %.4g (вариант: %s)",
		g.Metric.Name, metricValue, g.Threshold, variant,
	)
	switch action {
	case "rollback":
		return w.doRollback(ctx, exp, rampPlan, g, reason, metricValue)

	case "step-back":
		return w.doStepBack(ctx, exp, rampPlan, g, reason, metricValue)

	default: // "pause" и любое неизвестное значение → pause
		return w.doPause(ctx, exp, rampPlan, g, reason, metricValue)
	}
}

func (w *GuardrailWorker) doPause(
	ctx context.Context,
	exp *entities.Experiment,
	plan *entities.RampPlan,
	g *entities.Guardrail,
	reason string,
	metricValue float64,
) error {
	w.logger.Infof("[GUARDRAIL] Autopilot PAUSE: exp=%s reason=%q", exp.ID, reason)

	if _, err := w.experimentService.UpdateExperimentStatus(&command.UpdateExperimentStatusCommand{
		Ctx:       ctx,
		ChangedBy: g.UserID,
		ID:        exp.ID,
		Status:    entities.StatusPaused,
		Reason:    reason,
	}); err != nil {
		return fmt.Errorf("pause experiment: %w", err)
	}
	metrics.GuardrailAutopilotActionsTotal.WithLabelValues("pause").Inc()
	w.logger.Infof("[GUARDRAIL] Autopilot PAUSE: exp=%s reason=%q", exp.ID, reason)
	if plan != nil {
		err := plan.UpdateEnabled(false, entities.RampPlanStatusPaused)
		if err != nil {
			w.logger.Errorf("[GUARDRAIL] Pause experiment: failed to update enabled state of ramp plan: %v", err)
			return err
		}
		if err = w.rampPlanRepo.UpdateRampPlanStatus(ctx, plan); err != nil {
			w.logger.Errorf("[GUARDRAIL] Autopilot PAUSE: failed to pause ramp plan %s: %v", plan.ExperimentID, err)
			return err
		}
		decision := entities.NewRampDecision(plan.ExperimentID, g.MetricID, plan.CurrentStage, nil, string(entities.Pause), reason, "guardrail", metricValue, nil)
		err = w.rampPlanRepo.RecordDecision(ctx, decision)
		if err != nil {
			w.logger.Errorf("[GUARDRAIL] Autopilot PAUSE: failed to record decision: %v", err)
			return err
		}
	}

	w.notify(exp, g.MetricID, entities.EventGuardrailResolved, reason, "high", "guardrail", map[string]interface{}{
		"guardrail_id": g.ID,
		"metric_name":  g.Metric.Name,
		"metric_value": metricValue,
		"threshold":    g.Threshold,
		"new_status":   "paused",
	})
	return nil
}

func (w *GuardrailWorker) doRollback(
	ctx context.Context,
	exp *entities.Experiment,
	plan *entities.RampPlan,
	g *entities.Guardrail,
	reason string,
	metricValue float64,
) error {
	w.logger.Infof("[GUARDRAIL] Autopilot ROLLBACK: exp=%s reason=%q", exp.ID, reason)
	experiment, err := w.experimentRepo.GetByID(ctx, exp.ID)
	if err != nil {
		w.logger.Errorf("[GUARDRAIL] Failed to get experiment: %v", err)
		return err
	}
	if err := w.experimentRepo.RollbackToControl(ctx, experiment, g.UserID, reason); err != nil {
		return fmt.Errorf("[GUARDRAIL] rollback to control: %w", err)
	}
	metrics.GuardrailAutopilotActionsTotal.WithLabelValues("rollback").Inc()

	if plan != nil {
		err := plan.UpdateEnabled(false, entities.RampPlanStatusRollback)
		if err != nil {
			w.logger.Errorf("[GUARDRAIL] Pause experiment: failed to update enabled state of ramp plan: %v", err)
			return err
		}
		if err := w.rampPlanRepo.UpdateRampPlanStatus(ctx, plan); err != nil {
			w.logger.Errorf("[GUARDRAIL] Autopilot ROLLBACK: failed to mark ramp plan %s failed: %v", plan.ExperimentID, err)
			return err
		}
		decision := entities.NewRampDecision(plan.ExperimentID, g.MetricID, plan.CurrentStage, nil, string(entities.Rollback), reason, "guardrail", metricValue, nil)

		err = w.rampPlanRepo.RecordDecision(ctx, decision)
		if err != nil {
			w.logger.Errorf("[GUARDRAIL] Autopilot ROLLBACK: failed to record decision: %v", err)
			return err
		}
	}

	w.notify(exp, g.MetricID, entities.EventGuardrailResolved, reason, "critical", "guardrail", map[string]interface{}{
		"guardrail_id": g.ID,
		"metric_name":  g.Metric.Name,
		"metric_value": metricValue,
		"threshold":    g.Threshold,
		"action":       "rolled back to control variant",
	})
	return nil
}

func (w *GuardrailWorker) doStepBack(
	ctx context.Context,
	exp *entities.Experiment,
	plan *entities.RampPlan,
	g *entities.Guardrail,
	reason string,
	metricValue float64,
) error {
	if plan == nil || plan.CurrentStage == 0 {
		w.logger.Infof("[GUARDRAIL] Autopilot STEP_BACK: exp=%s has no ramp plan or is at stage 0 — degrading to pause", exp.ID)
		return w.doPause(ctx, exp, plan, g, reason+" (step_back деградировал до pause: нулевая ступень)", metricValue)
	}

	prevStageIdx := plan.CurrentStage - 1
	prevTraffic := plan.Stages[prevStageIdx].TrafficPercent
	err := plan.UpdateStage(prevStageIdx)
	if err != nil {
		w.logger.Errorf("[GUARDRAIL] Pause experiment: failed to update enabled state of ramp plan: %v", err)
		return err
	}
	w.logger.Infof("[GUARDRAIL] Autopilot STEP_BACK: exp=%s stage %d→%d (%.0f%%→%.0f%%) reason=%q",
		exp.ID,
		plan.CurrentStage, prevStageIdx,
		plan.Stages[plan.CurrentStage].TrafficPercent*100, prevTraffic*100,
		reason,
	)

	if _, err := w.experimentService.UpdateAudiencePercent(&command.UpdateAudiencePercentCommand{
		Ctx:          ctx,
		ExperimentID: exp.ID, Percent: prevTraffic, Reason: reason, ChangedBy: g.UserID,
	}); err != nil {
		w.logger.Errorf("[GUARDRAIL] Pause experiment: failed to update audience percent: %v", err)
		return fmt.Errorf("[GUARDRAIL] step_back UpdateAudiencePercent: %w", err)
	}
	metrics.GuardrailAutopilotActionsTotal.WithLabelValues("step_back").Inc()
	metrics.RampStepBacksTotal.WithLabelValues(exp.ID.String()).Inc()

	if err := w.rampPlanRepo.UpdateCurrentStage(ctx, plan); err != nil {
		w.logger.Errorf("[GUARDRAIL] failed to update ramp plan: %v", err)
		return fmt.Errorf("[GUARDRAIL] step_back UpdateCurrentStage: %w", err)
	}
	decision := entities.NewRampDecision(plan.ExperimentID, g.MetricID, plan.CurrentStage, &prevStageIdx, string(entities.StepBack), reason, "guardrail", metricValue, nil)

	err = w.rampPlanRepo.RecordDecision(ctx, decision)
	if err != nil {
		w.logger.Errorf("[GUARDRAIL] failed to record decision: %v", err)
		return fmt.Errorf("[GUARDRAIL] record decision error: %w", err)
	}
	w.notify(exp, g.MetricID, entities.EventGuardrailResolved, reason, "high", "guardrail", map[string]interface{}{
		"guardrail_id": g.ID,
		"metric_name":  g.Metric.Name,
		"metric_value": metricValue,
		"threshold":    g.Threshold,
		"stage_from":   plan.CurrentStage,
		"stage_to":     prevStageIdx,
		"traffic_from": plan.Stages[plan.CurrentStage].TrafficPercent,
		"traffic_to":   prevTraffic,
	})
	return nil
}

func (w *GuardrailWorker) notify(
	exp *entities.Experiment,
	metricID uuid.UUID,
	event entities.NotificationEvent,
	message, severity, environment string,
	details map[string]interface{},
) {
	if err := w.notificationService.SendNotification(&command.SendNotificationCommand{
		Ctx:            context.Background(),
		ExperimentID:   exp.ID,
		ExperimentName: exp.Name,
		MetricID:       metricID,
		Event:          event,
		Severity:       severity,
		Message:        message,
		Environment:    environment,
		Details:        details,
		Timestamp:      time.Now(),
	}); err != nil {
		w.logger.Errorf("[GUARDRAIL] GuardrailWorker: failed to send notification for event %s exp=%s: %v",
			event, exp.ID, err)
	}
}
