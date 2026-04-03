package notifaccept

import (
	"github.com/go-playground/mold/v4"
	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"go.uber.org/fx"

	"backend/internal/application/interfaces"
	"backend/internal/infra/logger"
)

type Route struct {
	validator              *validator.Validate
	logger                 *logger.Logger
	conform                *mold.Transformer
	notificationController interfaces.NotifController
}
type FxOpts struct {
	fx.In
	Validator              *validator.Validate
	NotificationController interfaces.NotifController
	Logger                 *logger.Logger
	Router                 *echo.Echo
	Conform                *mold.Transformer
}

func NewRouter(opts FxOpts) *Route {
	router := &Route{
		validator:              opts.Validator,
		notificationController: opts.NotificationController,
		logger:                 opts.Logger,
		conform:                opts.Conform,
	}
	notificationGroup := opts.Router.Group("/api/v1/notifications")

	notificationGroup.POST("/accept", router.acceptNotification)
	return router
}
