package feature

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
	authService    interfaces.AuthService
	validator      *validator.Validate
	logger         *logger.Logger
	featureService interfaces.FeatureService
	conform        *mold.Transformer
}
type FxOpts struct {
	fx.In
	AuthService    interfaces.AuthService
	Validator      *validator.Validate
	Logger         *logger.Logger
	Router         *echo.Echo
	FeatureService interfaces.FeatureService
	Conform        *mold.Transformer
}

func NewRouter(opts FxOpts) *Route {
	router := &Route{
		authService:    opts.AuthService,
		validator:      opts.Validator,
		logger:         opts.Logger,
		featureService: opts.FeatureService,
		conform:        opts.Conform,
	}
	featureGroup := opts.Router.Group("/api/v1/flags")

	featureGroup.POST("", router.createFeature, middlewares.NewAuth(opts.AuthService, []string{"admin"}))
	featureGroup.GET("", router.getFeatures, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter", "viewer"}))
	featureGroup.GET("/:id", router.getFeatureByID, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter", "viewer"}))
	featureGroup.PATCH("/:id", router.updateFeatureByID, middlewares.NewAuth(opts.AuthService, []string{"admin"}))

	return router
}
