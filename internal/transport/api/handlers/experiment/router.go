package experiment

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
	authService          interfaces.AuthService
	validator            *validator.Validate
	logger               *logger.Logger
	experimentService    interfaces.ExperimentService
	approvalGroupService interfaces.ApprovalGroupService
	conform              *mold.Transformer
	notificationService  interfaces.NotificationService
}
type FxOpts struct {
	fx.In
	AuthService          interfaces.AuthService
	NotificationService  interfaces.NotificationService
	Validator            *validator.Validate
	Logger               *logger.Logger
	Router               *echo.Echo
	ApprovalGroupService interfaces.ApprovalGroupService
	ExperimentService    interfaces.ExperimentService
	Conform              *mold.Transformer
	Config               *config.Config
}

func NewRouter(opts FxOpts) *Route {
	router := &Route{
		notificationService:  opts.NotificationService,
		authService:          opts.AuthService,
		validator:            opts.Validator,
		logger:               opts.Logger,
		approvalGroupService: opts.ApprovalGroupService,
		experimentService:    opts.ExperimentService,
		conform:              opts.Conform,
	}
	experimentGroup := opts.Router.Group("/api/v1/experiments")
	if !opts.Config.IsControl && !opts.Config.IsEvent {
		experimentGroup.POST("/decide", router.getRuntimeDecide, middlewares.NewAuth(opts.AuthService, []string{}))
	} else {
		if opts.Config.IsTest {
			experimentGroup.POST("/decide", router.getRuntimeDecide, middlewares.NewAuth(opts.AuthService, []string{}))
		}
		experimentGroup.POST("", router.createExperiment, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter"}))
		experimentGroup.GET("", router.getExperiments, middlewares.NewAuth(opts.AuthService, []string{}))
		experimentGroup.GET("/:id", router.getExperimentByID, middlewares.NewAuth(opts.AuthService, []string{}))
		experimentGroup.GET("/:id/versions", router.getExperimentVersions, middlewares.NewAuth(opts.AuthService, []string{}))
		experimentGroup.GET("/:id/versions/:verId", router.getExperimentVersionByID, middlewares.NewAuth(opts.AuthService, []string{}))
		experimentGroup.PATCH("/:id", router.updateExperimentByID, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter"}))
		experimentGroup.PATCH("/:id/status", router.updateExperimentStatus, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter"}))
		experimentGroup.PATCH("/:id/salt", router.updateExperimentSalt, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter"}))
		experimentGroup.POST("/:id/review", router.createReview, middlewares.NewAuth(opts.AuthService, []string{"admin", "approver"}))
		experimentGroup.POST("/targeting", router.addTargetingFields, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter"}))
		experimentGroup.DELETE("/targeting", router.removeTargetingFields, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter"}))
		experimentGroup.GET("/targeting", router.getTargetingFields, middlewares.NewAuth(opts.AuthService, []string{"admin", "viewer", "experimenter"}))
	}
	return router
}
