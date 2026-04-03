package approval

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

// @Summary	Получение решений
// @Tags			approval-group
// @Accept			json
// @Produce		json
// @Router			/api/v1/approval-group/decisions [get]
// @Security Bearer
// @Param       experimentId    query     string  false  "ID эксперимента"
// @Param       approverId     query     string  false  "ID аппрувера"
// @Param       experimenterId  query     string  false  "ID создателя (экспериментатора)"
// @Param       version         query     int     false  "Версия эксперимента (>=1)"
// @Param       decision        query     string  false  "Тип решения(approved/draft/rejected)"
// @Param       page            query     int     false  "Номер страницы" default(0)
// @Param       size            query     int     false  "Размер страницы" default(20)
// @Success		200		{object}	response.GetAllDecisionsResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getAllDecisions(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)

	var data request.GetAllDecisionsRequest

	if err := c.Bind(&data); err != nil {
		log.Errorf("bind data error: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, "bind data error")
	}

	if err := h.validator.Struct(data); err != nil {
		newerr := validate.ParseValidationError(err)
		log.Errorf("validate data error: %v", newerr)

		return echo.NewHTTPError(http.StatusUnprocessableEntity, newerr)
	}
	getAllUserCommand, err := data.ToGetAllDecisionsQuery(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, err)
	}
	commandResult, err := h.approvalGroupService.GetAllDecisions(getAllUserCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	res := response.GetAllDecisionsResponse{
		Decisions: make([]response.DecisionResponse, 0, len(commandResult.Result)),
	}
	for _, result := range commandResult.Result {
		res.Decisions = append(res.Decisions, mapper.ToDecisionResponse(result))
	}
	return c.JSON(http.StatusOK, res)
}

// @Summary	Получение апрув группы по айди экспериментатора
// @Tags			approval-group
// @Accept			json
// @Produce		json
// @Router			/api/v1/approval-group/{id} [get]
// @Security Bearer
// @Param		id  path string true "approval group id"
// @Success		200		{object}	response.ApprovalGroupResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getApprovalGroupByID(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)

	var data request.GetApprovalGroupRequest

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
	getApprovalGrouptCommand, err := data.ToGetApprovalGroupQuery(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, err)
	}
	commandResult, err := h.approvalGroupService.GetApprovalGroup(getApprovalGrouptCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToApprovalGroupResponse(commandResult.Result))
}

// @Summary	Поменять апрув группу по айди экспериментатора
// @Tags			approval-group
// @Accept			json
// @Produce		json
// @Router			/api/v1/approval-group/{id} [patch]
// @Security Bearer
// @Param		id  path string true "approval group id"
// @Param			request	body		request.UpdateApprovalGroupRequest	true	"body"
// @Success		200		{object}	response.ApprovalGroupResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		409		{object}	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) updateApprovalGroup(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)

	var data request.UpdateApprovalGroupRequest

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
	updateApprovalGroupCommand, err := data.ToUpdateApprovalGroupCommand(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, err)
	}
	commandResult, err := h.approvalGroupService.UpdateApprovalGroup(updateApprovalGroupCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToApprovalGroupResponse(commandResult.Result))
}

// @Summary	Добавить участиков для апрув группы
// @Tags			approval-group
// @Accept			json
// @Produce		json
// @Router			/api/v1/approval-group/{id}/members [post]
// @Security Bearer
// @Param		id  path string true "approval group id"
// @Param			request	body		request.AddApproversToGroupRequest	true	"body"
// @Success		200		{object}	response.ApprovalGroupResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		409		{object}	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) addApprovalGroupMembers(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)

	var data request.AddApproversToGroupRequest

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
	updateApprovalGroupCommand, err := data.ToAddApproversToGroupCommand(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, err)
	}
	commandResult, err := h.approvalGroupService.AddApproversToGroup(updateApprovalGroupCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToApprovalGroupResponse(commandResult.Result))
}

// @Summary	Удалить участиков для апрув группы
// @Tags			approval-group
// @Accept			json
// @Produce		json
// @Router			/api/v1/approval-group/{id}/members [delete]
// @Security Bearer
// @Param		id  path string true "approval group id"
// @Param			request	body		request.RemoveApprovesFromGroupRequest	true	"body"
// @Success		200		{object}	response.ApprovalGroupResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) removeApprovalGroupMembers(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)

	var data request.RemoveApprovesFromGroupRequest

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
	updateApprovalGroupCommand, err := data.ToRemoveApprovesFromGroupCommand(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, err)
	}
	commandResult, err := h.approvalGroupService.RemoveApproversFromGroup(updateApprovalGroupCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	log.Infof("%v", commandResult)
	return c.JSON(http.StatusOK, mapper.ToApprovalGroupResponse(commandResult.Result))
}

// @Summary	Создание группы
// @Tags			approval-group
// @Accept			json
// @Produce		json
// @Router			/api/v1/approval-group [post]
// @Security Bearer
// @Param			request	body		request.CreateApprovalGroupRequest	true	"body"
// @Success		201		{object}	response.ApprovalGroupResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		409		{object}	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) createApprovalGroup(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)

	var data request.CreateApprovalGroupRequest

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
	createApprovalGrouptCommand, err := data.ToCreateApprovalGroupCommand(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, err)
	}
	commandResult, err := h.approvalGroupService.CreateApprovalGroup(createApprovalGrouptCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusCreated, mapper.ToApprovalGroupResponse(commandResult.Result))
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
