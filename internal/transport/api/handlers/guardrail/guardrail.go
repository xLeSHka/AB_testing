package guardrail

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

// @Summary	создать гвардрейл
// @Tags			guardrail
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/guardrails [post]
// @Security Bearer
// @Param		id  path string true "experiment  id"
// @Param			request	body		request.CreateGuardrailRequest	true	"body"
// @Success		201		{object}	response.GuardrailResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) createGuardrail(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	id, _ := transport.ParseAuthHeader(c)
	var data request.CreateGuardrailRequest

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
	guardrailCommand, err := data.ToCreateGuardrailCommand(id, c.Request().Context())
	if err != nil {
		log.Errorf("create guardrail command error: %v", err)
		return h.handleError(log, err)
	}
	commandResult, err := h.guardrailService.CreateGuardrail(guardrailCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusCreated, mapper.ToGuardrailResponse(commandResult.Result))
}

// @Summary	получить гвардрейл по ключу
// @Tags			guardrail
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/guardrails/{guardrailId} [get]
// @Security Bearer
// @Param		id  path string true "experiment id"
// @Param		guardrailId  path string true "Guardrail id"
// @Success		200		{object}	response.GuardrailResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getGuardrailByID(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)
	var data request.GetGuardrailByIDRequest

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
	command, err := data.ToGetGuardrailByIDQuery(c.Request().Context())
	if err != nil {
		log.Errorf("get guardrail command error: %v", err)
		return h.handleError(log, err)
	}
	commandResult, err := h.guardrailService.GetGuardrailByID(command)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToGuardrailResponse(commandResult.Result))
}

// @Summary обновить гвардрейл по айди
// @Tags			guardrail
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/guardrails/{guardrailId} [put]
// @Security Bearer
// @Param		id  path string true "experiment id"
// @Param		guardrailId  path string true "Guardrail id"
// @Param			request	body		request.UpdateGuardrailRequest	true	"body"
// @Success		200		{object}	response.GuardrailResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) updateGuardrail(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	id, _ := transport.ParseAuthHeader(c)
	var data request.UpdateGuardrailRequest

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
	guardrail, err := data.ToUpdateGuardrailCommand(id, c.Request().Context())
	if err != nil {
		log.Errorf("update guardrail command error: %v", err)
		return h.handleError(log, err)
	}
	log.Infof("[GUARDRAIL] Update guardrail: %v", guardrail)
	commandResult, err := h.guardrailService.UpdateGuardrail(guardrail)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToGuardrailResponse(commandResult.Result))
}

// @Summary	получить все гвардрейлы эксперимента
// @Tags			guardrail
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/guardrails [get]
// @Security Bearer
// @Param		id  path string true "experiment id"
// @Param		enabled  query bool true "enabled or not"
// @Success		200		{object}	response.ListGuardrailsResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getGuardrailList(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)
	var data request.GetListGuardrailsRequest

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
	guardrail, err := data.ToGetAllGuardrailsQuery(c.Request().Context())
	if err != nil {
		log.Errorf("get guardrail list error: %v", err)
		return h.handleError(log, err)
	}
	commandResult, err := h.guardrailService.GetAllGuardrails(guardrail)
	if err != nil {
		return h.handleError(log, err)
	}
	res := make([]response.GuardrailResponse, 0, len(commandResult.Result))
	for _, event := range commandResult.Result {
		res = append(res, mapper.ToGuardrailResponse(event))
	}
	return c.JSON(http.StatusOK, response.ListGuardrailsResponse{
		Guardrails: res,
	})
}

// @Summary	получить все гвардрейл инциденты с пагинацией
// @Tags			guardrail
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/guardrails/{guardrailId}/incidents [get]
// @Security Bearer
// @Param		id  path string true "experiment id"
// @Param		guardrailId  path string true "Guardrail id"
// @Param       page            query     int     false  "Номер страницы" default(0)
// @Param       size            query     int     false  "Размер страницы" default(20)
// @Success		200		{object}	response.ListGuardrailIncidentsResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getGuardrailIncidentsList(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)
	var data request.GetListGuardrailIncidents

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
	guardrail, err := data.ToGetGuardrailIncidents(c.Request().Context())
	if err != nil {
		log.Errorf("get guardrail list error: %v", err)
		return h.handleError(log, err)
	}
	commandResult, err := h.guardrailService.GetGuardrailIncidents(guardrail)
	if err != nil {
		return h.handleError(log, err)
	}
	res := make([]response.GuardrailIncidentResponse, 0, len(commandResult.Result))
	for _, incident := range commandResult.Result {
		res = append(res, mapper.ToGuardrailIncident(incident))
	}
	return c.JSON(http.StatusOK, response.ListGuardrailIncidentsResponse{
		Incidents: res,
		Total:     commandResult.Total,
	})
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
