package learning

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
	authService     interfaces.AuthService
	validator       *validator.Validate
	logger          *logger.Logger
	learningService interfaces.LearningService
	conform         *mold.Transformer
}
type FxOpts struct {
	fx.In
	AuthService     interfaces.AuthService
	Validator       *validator.Validate
	Logger          *logger.Logger
	Router          *echo.Echo
	LearningService interfaces.LearningService
	Conform         *mold.Transformer
}

func NewRouter(opts FxOpts) *Route {
	router := &Route{
		authService:     opts.AuthService,
		validator:       opts.Validator,
		logger:          opts.Logger,
		learningService: opts.LearningService,
		conform:         opts.Conform,
	}
	learningGroup := opts.Router.Group("/api/v1/experiments/:id/learnings")

	learningGroup.POST("", router.createLearning, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter"}))
	learningGroup.GET("", router.getLearning, middlewares.NewAuth(opts.AuthService, []string{}))
	learningGroup.PUT("", router.updateLearning, middlewares.NewAuth(opts.AuthService, []string{"admin", "experimenter"}))
	learningGroup.GET("/similar", router.findSimilar, middlewares.NewAuth(opts.AuthService, []string{}))
	learningGroup.GET("/versions", router.getAllLearningVersion, middlewares.NewAuth(opts.AuthService, []string{}))
	learningGroup.GET("/versions/:verId", router.getLearningVersion, middlewares.NewAuth(opts.AuthService, []string{}))
	return router
}
