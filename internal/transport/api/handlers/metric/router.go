package metric

import (
	"github.com/go-playground/mold/v4"
	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"go.uber.org/fx"

	"backend/internal/application/interfaces"
	"backend/internal/infra/logger"
	"backend/internal/transport/api/middlewares"
)

type Route struct {
	authService         interfaces.AuthService
	validator           *validator.Validate
	logger              *logger.Logger
	metricService       interfaces.MetricService
	conform             *mold.Transformer
	notificationService interfaces.NotificationService
}
type FxOpts struct {
	fx.In
	AuthService         interfaces.AuthService
	Validator           *validator.Validate
	Logger              *logger.Logger
	Router              *echo.Echo
	NotificationService interfaces.NotificationService
	MetricService       interfaces.MetricService
	Conform             *mold.Transformer
}

func NewRouter(opts FxOpts) *Route {
	router := &Route{
		notificationService: opts.NotificationService,
		authService:         opts.AuthService,
		validator:           opts.Validator,
		logger:              opts.Logger,
		metricService:       opts.MetricService,
		conform:             opts.Conform,
	}
	guardrailGroup := opts.Router.Group("/api/v1/experiments/:id/metrics")

	guardrailGroup.POST("", router.createMetric, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter"}))
	guardrailGroup.GET("", router.getMetricList, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter", "viewer"}))
	guardrailGroup.PUT("/:metricID", router.updateMetric, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter"}))
	// guardrailGroup.DELETE("/:metricID", router.deleteMetric, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter"}))
	guardrailGroup.GET("/:metricID", router.getMetricByID, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter", "viewer"}))
	return router
}
