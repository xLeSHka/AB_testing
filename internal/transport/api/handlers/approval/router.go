package approval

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
	authService          interfaces.AuthService
	validator            *validator.Validate
	logger               *logger.Logger
	approvalGroupService interfaces.ApprovalGroupService
	conform              *mold.Transformer
}
type FxOpts struct {
	fx.In
	AuthService          interfaces.AuthService
	Validator            *validator.Validate
	Logger               *logger.Logger
	Router               *echo.Echo
	ApprovalGroupService interfaces.ApprovalGroupService
	Conform              *mold.Transformer
}

func NewRouter(opts FxOpts) *Route {
	router := &Route{
		authService:          opts.AuthService,
		validator:            opts.Validator,
		logger:               opts.Logger,
		approvalGroupService: opts.ApprovalGroupService,
		conform:              opts.Conform,
	}
	experimentGroup := opts.Router.Group("/api/v1/approval-group")

	experimentGroup.POST("", router.createApprovalGroup, middlewares.NewAuth(opts.AuthService, []string{"admin"}))
	experimentGroup.GET("/decisions", router.getAllDecisions, middlewares.NewAuth(opts.AuthService, []string{}))
	experimentGroup.GET("/:id", router.getApprovalGroupByID, middlewares.NewAuth(opts.AuthService, []string{}))
	experimentGroup.PATCH("/:id", router.updateApprovalGroup, middlewares.NewAuth(opts.AuthService, []string{"admin"}))
	experimentGroup.POST("/:id/members", router.addApprovalGroupMembers, middlewares.NewAuth(opts.AuthService, []string{"admin"}))
	experimentGroup.DELETE("/:id/members", router.removeApprovalGroupMembers, middlewares.NewAuth(opts.AuthService, []string{"admin"}))
	return router
}
