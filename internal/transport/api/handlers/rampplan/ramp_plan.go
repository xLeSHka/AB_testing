package rampplan

import (
	"context"
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"

	"backend/internal/domain/entities"
	"backend/internal/infra/logger"
	"backend/internal/infra/validate"
	"backend/internal/transport/api/dto/mapper"
	"backend/internal/transport/api/dto/request"
	"backend/internal/transport/api/dto/response"
	"backend/pkg/transport"
)

// @Summary	Получение плана автопилота
// @Tags			rampplan
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/ramp-plan [get]
// @Security Bearer
// @Param		id  path string true "experiment id"
// @Success		200		{object}	response.RampPlanResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getRampPlanByExperimentID(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)

	var data request.GetRampPlanByExperimentIDRequest

	if err := c.Bind(&data); err != nil {
		log.Errorf("bind data error: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, "bind data error")
	}

	if err := h.validator.Struct(data); err != nil {
		newerr := validate.ParseValidationError(err)
		log.Errorf("validate data error: %v", newerr)

		return echo.NewHTTPError(http.StatusUnprocessableEntity, newerr)
	}
	getCommand, err := data.ToGetRampPlanByExperimentIDQuery(c.Request().Context())
	if err != nil {
		return h.handleError(log, err)
	}
	commandResult, err := h.rampService.GetRampPlanByExperimentID(getCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToRampPlanResponse(commandResult.Result))
}

// @Summary	Получение решений автопеилота
// @Tags			rampplan
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/ramp-plan/decisions [get]
// @Security Bearer
// @Param		id  path string true "experiment id"
// @Success		200		{object}	response.ListRampPlanDecisions
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getRampPlanDecisions(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)

	var data request.GetRampPlanDecisionsRequest

	if err := c.Bind(&data); err != nil {
		log.Errorf("bind data error: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, "bind data error")
	}

	if err := h.validator.Struct(data); err != nil {
		newerr := validate.ParseValidationError(err)
		log.Errorf("validate data error: %v", newerr)

		return echo.NewHTTPError(http.StatusUnprocessableEntity, newerr)
	}
	getAllUserCommand, err := data.ToGetRampPlanDecisionsCommand(c.Request().Context())
	if err != nil {
		return h.handleError(log, err)
	}
	commandResult, err := h.rampService.GetRampDecisions(getAllUserCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	res := make([]response.RampPlanDecisionResponse, 0, len(commandResult.Result))
	for _, result := range commandResult.Result {
		res = append(res, mapper.ToRampPlanDecision(result))
	}
	return c.JSON(http.StatusOK, response.ListRampPlanDecisions{
		Decisions: res,
	})
}

// @Summary	Остановить автопилот
// @Tags			rampplan
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/ramp-plan/pause [post]
// @Security Bearer
// @Param		id  path string true "experiment id"
// @Success		200		{object}	response.RampPlanResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		409		{object}	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) pauseRampPlan(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	id, _ := transport.ParseAuthHeader(c)

	var data request.PauseRampPlanRequest

	if err := c.Bind(&data); err != nil {
		log.Errorf("bind data error: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, "bind data error")
	}
	err := h.conform.Struct(context.Background(), &data)
	if err != nil {
		log.Errorf("conform data error: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, "conform data error")
	}
	if err := h.validator.Struct(data); err != nil {
		newerr := validate.ParseValidationError(err)
		log.Errorf("validate data error: %v", newerr)

		return echo.NewHTTPError(http.StatusUnprocessableEntity, newerr)
	}
	getRampPlanCommand, err := data.ToPauseRampPlanCommand(id, c.Request().Context())
	if err != nil {
		return h.handleError(log, err)
	}
	commandResult, err := h.rampService.UpdateRampPlanStatus(getRampPlanCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToRampPlanResponse(commandResult.Result))
}

// @Summary	Обновить автопилот
// @Tags			rampplan
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/ramp-plan [put]
// @Security Bearer
// @Param		id  path string true "experiment  id"
// @Param			request	body		request.UpdateRampPlanRequest	true	"body"
// @Success		200		{object}	response.RampPlanResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		409		{object}	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) updateRampPlan(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)
	var data request.UpdateRampPlanRequest

	if err := c.Bind(&data); err != nil {
		log.Errorf("bind data error: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, "bind data error")
	}
	err := h.conform.Struct(context.Background(), &data)
	if err != nil {
		log.Errorf("conform data error: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, "conform data error")
	}
	if err := h.validator.Struct(data); err != nil {
		newerr := validate.ParseValidationError(err)
		log.Errorf("validate data error: %v", newerr)

		return echo.NewHTTPError(http.StatusUnprocessableEntity, newerr)
	}
	updateRampPlanCommand, err := data.ToUpdateRampPlanCommand(c.Request().Context())
	if err != nil {
		return h.handleError(log, err)
	}
	commandResult, err := h.rampService.UpdateRampPlan(updateRampPlanCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToRampPlanResponse(commandResult.Result))
}

// @Summary	Перезаписать стадию автопилота
// @Tags			rampplan
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/ramp-plan/override [post]
// @Security Bearer
// @Param		id  path string true "experiment  id"
// @Param targetStage query string true "target stage"
// @Success		200		{object}	response.RampPlanResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		409		{object}	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) overrideStage(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	id, _ := transport.ParseAuthHeader(c)
	var data request.OverrideStageRequest

	if err := c.Bind(&data); err != nil {
		log.Errorf("bind data error: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, "bind data error")
	}
	err := h.conform.Struct(context.Background(), &data)
	if err != nil {
		log.Errorf("conform data error: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, "conform data error")
	}
	if err := h.validator.Struct(data); err != nil {
		newerr := validate.ParseValidationError(err)
		log.Errorf("validate data error: %v", newerr)

		return echo.NewHTTPError(http.StatusUnprocessableEntity, newerr)
	}
	updateRampPlanCommand, err := data.ToOverrideStageCommand(id, c.Request().Context())
	if err != nil {
		return h.handleError(log, err)
	}
	commandResult, err := h.rampService.OverrideStage(updateRampPlanCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToRampPlanResponse(commandResult.Result))
}

// @Summary	Возобновить автопилот
// @Tags			rampplan
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/ramp-plan/resume [post]
// @Security Bearer
// @Param		id  path string true "experiment  id"
// @Success		200		{object}	response.RampPlanResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		409		{object}	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) resumeRampPlan(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	id, _ := transport.ParseAuthHeader(c)

	var data request.ResumeRampPlanRequest

	if err := c.Bind(&data); err != nil {
		log.Errorf("bind data error: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, "bind data error")
	}
	err := h.conform.Struct(context.Background(), &data)
	if err != nil {
		log.Errorf("conform data error: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, "conform data error")
	}
	if err := h.validator.Struct(data); err != nil {
		newerr := validate.ParseValidationError(err)
		log.Errorf("validate data error: %v", newerr)

		return echo.NewHTTPError(http.StatusUnprocessableEntity, newerr)
	}
	updateRampPlanCommand, err := data.ToResumeRampPlanCommand(id, c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, err)
	}
	commandResult, err := h.rampService.UpdateRampPlanStatus(updateRampPlanCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToRampPlanResponse(commandResult.Result))
}

// @Summary	Обновить статус автопилота
// @Tags			rampplan
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/ramp-plan/status [post]
// @Security Bearer
// @Param		id  path string true "experiment  id"
// @Param	request	body		request.UpdateRampStatus	true	"body"
// @Success		200		{object}	response.RampPlanResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		409		{object}	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) updateStatusRampPlan(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)

	var data request.UpdateRampStatus

	if err := c.Bind(&data); err != nil {
		log.Errorf("bind data error: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, "bind data error")
	}
	err := h.conform.Struct(context.Background(), &data)
	if err != nil {
		log.Errorf("conform data error: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, "conform data error")
	}
	if err := h.validator.Struct(data); err != nil {
		newerr := validate.ParseValidationError(err)
		log.Errorf("validate data error: %v", newerr)

		return echo.NewHTTPError(http.StatusUnprocessableEntity, newerr)
	}
	updateRampPlanCommand, err := data.ToUpdateRampStatus(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, err)
	}
	commandResult, err := h.rampService.UpdateRampPlanStatus(updateRampPlanCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToRampPlanResponse(commandResult.Result))
}

// @Summary	Создание плана автопилота
// @Tags			rampplan
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/ramp-plan [post]
// @Security Bearer
// @Param		id  path string true "experiment  id"
// @Param			request	body		request.CreateRampPlanRequest	true	"body"
// @Success		201		{object}	response.RampPlanResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		409		{object}	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) createRampPlan(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	id, _ := transport.ParseAuthHeader(c)

	var data request.CreateRampPlanRequest

	if err := c.Bind(&data); err != nil {
		log.Errorf("bind data error: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, "bind data error")
	}
	err := h.conform.Struct(context.Background(), &data)
	if err != nil {
		log.Errorf("conform data error: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, "conform data error")
	}
	if err := h.validator.Struct(data); err != nil {
		newerr := validate.ParseValidationError(err)
		log.Errorf("validate data error: %v", newerr)

		return echo.NewHTTPError(http.StatusUnprocessableEntity, newerr)
	}
	createRampPlanCommand, err := data.ToCreateRampPlanCommand(id, c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, err)
	}
	commandResult, err := h.rampService.CreateRampPlan(createRampPlanCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusCreated, mapper.ToRampPlanResponse(commandResult.Result))
}

func (h *Route) handleError(l *logger.Logger, err error) error {
	l.Errorf("Error: %v", err)
	switch {
	case errors.Is(err, entities.ErrNotFound):
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	case errors.Is(err, entities.ErrAlreadyExists):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	case errors.Is(err, entities.ErrInvalidValue) || errors.Is(err, entities.ErrInvalidInput):
		return echo.NewHTTPError(http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, entities.ErrUnauthorized):
		return echo.NewHTTPError(http.StatusUnauthorized, err.Error())
	case errors.Is(err, entities.ErrForbidden):
		return echo.NewHTTPError(http.StatusForbidden, err.Error())
	case errors.Is(err, entities.ErrLocked):
		return echo.NewHTTPError(http.StatusLocked, err.Error())
	default:
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}
}
