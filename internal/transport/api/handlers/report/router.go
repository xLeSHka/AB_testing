package report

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
	authService   interfaces.AuthService
	validator     *validator.Validate
	logger        *logger.Logger
	reportService interfaces.ReportService
	dqService     interfaces.DataQualityService
	conform       *mold.Transformer
}
type FxOpts struct {
	fx.In
	AuthService   interfaces.AuthService
	Validator     *validator.Validate
	Logger        *logger.Logger
	Router        *echo.Echo
	ReportService interfaces.ReportService
	DqService     interfaces.DataQualityService
	Conform       *mold.Transformer
}

func NewRouter(opts FxOpts) *Route {
	router := &Route{
		authService:   opts.AuthService,
		validator:     opts.Validator,
		logger:        opts.Logger,
		reportService: opts.ReportService,
		dqService:     opts.DqService,
		conform:       opts.Conform,
	}
	guardrailGroup := opts.Router.Group("/api/v1/experiments/:id")

	guardrailGroup.GET("/report", router.getReport, middlewares.NewAuth(opts.AuthService, []string{"admin", "viewer", "experimenter"}))
	guardrailGroup.GET("/report-segment", router.getSegmentedReport, middlewares.NewAuth(opts.AuthService, []string{"admin", "viewer", "experimenter"}))
	guardrailGroup.GET("/insight", router.getInsight, middlewares.NewAuth(opts.AuthService, []string{"admin", "viewer", "experimenter"}))
	return router
}
