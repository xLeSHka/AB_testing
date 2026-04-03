package event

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
	authService  interfaces.AuthService
	validator    *validator.Validate
	logger       *logger.Logger
	conform      *mold.Transformer
	eventService interfaces.EventService
}
type FxOpts struct {
	fx.In
	AuthService  interfaces.AuthService
	Validator    *validator.Validate
	Logger       *logger.Logger
	Router       *echo.Echo
	Conform      *mold.Transformer
	EventService interfaces.EventService
	Config       *config.Config
}

func NewRouter(opts FxOpts) *Route {
	router := &Route{
		authService:  opts.AuthService,
		validator:    opts.Validator,
		logger:       opts.Logger,
		eventService: opts.EventService,
		conform:      opts.Conform,
	}
	eventGroup := opts.Router.Group("/api/v1/events")
	if opts.Config.IsEvent {
		eventGroup.POST("/process", router.acceptEvent, middlewares.NewAuth(opts.AuthService, []string{}))
		eventGroup.POST("/process/batch", router.acceptEventBatch, middlewares.NewAuth(opts.AuthService, []string{}))
	} else if opts.Config.IsControl {
		if opts.Config.IsTest {
			eventGroup.POST("/process", router.acceptEvent, middlewares.NewAuth(opts.AuthService, []string{}))
			eventGroup.POST("/process/batch", router.acceptEventBatch, middlewares.NewAuth(opts.AuthService, []string{}))
		}
		eventGroup.POST("", router.crateEvent, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter"}))
		eventGroup.GET("", router.getEventTypeList, middlewares.NewAuth(opts.AuthService, []string{"admin", "viewer", "experimenter"}))
		eventGroup.GET("/:key", router.getEventTypeByKey, middlewares.NewAuth(opts.AuthService, []string{"admin", "viewer", "experimenter"}))
		eventGroup.PUT("/:key", router.updateEventType, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter"}))
		eventGroup.DELETE("/:key", router.archiveEventTypeByKey, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter"}))
	}
	return router
}
