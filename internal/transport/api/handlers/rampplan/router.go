package rampplan

import (
	"github.com/go-playground/mold/v4"
	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"go.uber.org/fx"

	"backend/internal/application/interfaces"
	"backend/internal/infra/config"
	"backend/internal/infra/logger"
	"backend/internal/transport/api/middlewares"
)

type Route struct {
	authService interfaces.AuthService
	validator   *validator.Validate
	logger      *logger.Logger
	rampService interfaces.RampService
	conform     *mold.Transformer
}
type FxOpts struct {
	fx.In
	AuthService interfaces.AuthService
	Validator   *validator.Validate
	Logger      *logger.Logger
	Router      *echo.Echo
	RampService interfaces.RampService
	Conform     *mold.Transformer
	Config      *config.Config
}

func NewRouter(opts FxOpts) *Route {
	router := &Route{
		authService: opts.AuthService,
		validator:   opts.Validator,
		logger:      opts.Logger,
		rampService: opts.RampService,
		conform:     opts.Conform,
	}
	rampPlanGroup := opts.Router.Group("/api/v1/experiments/:id/ramp-plan")

	rampPlanGroup.POST("", router.createRampPlan, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter"}))
	rampPlanGroup.GET("", router.getRampPlanByExperimentID, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter", "viewer"}))
	rampPlanGroup.GET("/decisions", router.getRampPlanDecisions, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter", "viewer"}))
	rampPlanGroup.POST("/pause", router.pauseRampPlan, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter"}))
	rampPlanGroup.POST("/resume", router.resumeRampPlan, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter"}))
	rampPlanGroup.POST("/status", router.updateStatusRampPlan, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter"}))
	rampPlanGroup.POST("/override", router.overrideStage, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter"}))
	rampPlanGroup.PUT("", router.updateRampPlan, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter"}))

	return router
}
