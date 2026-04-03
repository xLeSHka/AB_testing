package autoramp

import (
	"context"
	"time"

	"go.uber.org/fx"

	"backend/internal/application/command"
	"backend/internal/application/interfaces"
	"backend/internal/domain/entities"
	"backend/internal/domain/repositories"
	"backend/internal/infra/config"
	"backend/internal/infra/logger"
)

type RampWorker struct {
	rampService  interfaces.RampService
	rampPlanRepo repositories.RampPlanRepository
	logger       *logger.Logger
	ticker       *time.Ticker
	duration     time.Duration
	stop         chan struct{}
}

func NewRampWorker(
	rampService interfaces.RampService,
	rampPlanRepo repositories.RampPlanRepository,
	logger *logger.Logger,
	config *config.Config,
	lc fx.Lifecycle,
) *RampWorker {
	w := &RampWorker{
		rampService:  rampService,
		rampPlanRepo: rampPlanRepo,
		logger:       logger,
		stop:         make(chan struct{}),
		duration:     config.RampDuration,
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if config.IsControl {
				go w.run()
				w.logger.Info("RampWorker started")
			}

			return nil
		},
		OnStop: func(ctx context.Context) error {
			if config.IsControl {
				w.stop <- struct{}{}
			}
			return nil
		},
	})

	return w
}

func (w *RampWorker) run() {
	w.ticker = time.NewTicker(w.duration)
	for {
		select {
		case <-w.ticker.C:
			w.evaluate()
		case <-w.stop:
			w.shutdown()
			w.logger.Infof("RampWorker shutting down")
			return
		}
	}
}

func (w *RampWorker) shutdown() {
	w.ticker.Stop()
}

func (w *RampWorker) evaluate() {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	w.logger.Infof("RampWorker evaluating")
	enabled := true
	plans, err := w.rampPlanRepo.GetPlans(ctx, &enabled, entities.RampPlanStatusActive, entities.StatusRunning)
	if err != nil {
		w.logger.Errorf("Ramp worker: failed to get active plans: %v", err)
		return
	}
	w.logger.Infof("Ramp worker: evaluating %d active plans", len(plans))

	for _, plan := range plans {
		if _, err = w.rampService.EvaluateRampStep(&command.EvaluateRampStepCommand{
			Ctx:  ctx,
			Plan: plan,
		}); err != nil {
			w.logger.Errorf("Ramp worker: error evaluating plan %s: %v", plan.ExperimentID, err)
		}
	}
}
