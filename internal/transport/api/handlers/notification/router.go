package notification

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
	notificationService interfaces.NotificationService
	conform             *mold.Transformer
}
type FxOpts struct {
	fx.In
	AuthService         interfaces.AuthService
	Validator           *validator.Validate
	Logger              *logger.Logger
	Router              *echo.Echo
	NotificationService interfaces.NotificationService
	Conform             *mold.Transformer
}

func NewRouter(opts FxOpts) *Route {
	router := &Route{
		authService:         opts.AuthService,
		validator:           opts.Validator,
		logger:              opts.Logger,
		notificationService: opts.NotificationService,
		conform:             opts.Conform,
	}
	notificationGroup := opts.Router.Group("/api/v1/notifications")

	notificationGroup.POST("", router.createNotificationRule, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter"}))
	notificationGroup.GET("", router.getNotificationRules, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter", "viewer"}))
	notificationGroup.PATCH("/:notificationID", router.updateNotificationRule, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter"}))
	notificationGroup.DELETE("/:notificationID", router.deleteNotificationRule, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter"}))
	notificationGroup.GET("/:notificationID", router.getNotificationRuleByID, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter", "viewer"}))
	return router
}
