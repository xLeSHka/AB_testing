package guardrail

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
	authService      interfaces.AuthService
	validator        *validator.Validate
	logger           *logger.Logger
	guardrailService interfaces.GuardrailService
	conform          *mold.Transformer
}
type FxOpts struct {
	fx.In
	AuthService     interfaces.AuthService
	Validator       *validator.Validate
	Logger          *logger.Logger
	Router          *echo.Echo
	GardrailService interfaces.GuardrailService
	Conform         *mold.Transformer
}

func NewRouter(opts FxOpts) *Route {
	router := &Route{
		authService:      opts.AuthService,
		validator:        opts.Validator,
		logger:           opts.Logger,
		guardrailService: opts.GardrailService,
		conform:          opts.Conform,
	}
	guardrailGroup := opts.Router.Group("/api/v1/experiments/:id/guardrails")

	guardrailGroup.POST("", router.createGuardrail, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter"}))
	guardrailGroup.GET("", router.getGuardrailList, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter", "viewer"}))
	guardrailGroup.GET("/:guardrailID/incidents", router.getGuardrailIncidentsList, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter", "viewer"}))
	guardrailGroup.PUT("/:guardrailID", router.updateGuardrail, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter"}))
	// guardrailGroup.DELETE("/:guardrailID", router.deleteGuardrail, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter"}))
	guardrailGroup.GET("/:guardrailID", router.getGuardrailByID, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter", "viewer"}))
	return router
}
