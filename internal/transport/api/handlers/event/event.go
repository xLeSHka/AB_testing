package event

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

// @Summary	Принять  ивент
// @Tags			event
// @Accept			json
// @Produce		json
// @Router			/api/v1/events/process [post]
// @Security Bearer
// @Param			request	body		request.AcceptEventRequest	true	"body"
// @Success		201		{object}	response.DecisionResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) acceptEvent(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)
	var data request.AcceptEventRequest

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
	eventsBatch, err := data.ToAcceptEventCommand(c.Request().Context())
	if err != nil {
		return h.handleError(log, err)
	}
	commandResult, err := h.eventService.ProcessEvent(eventsBatch)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusCreated, mapper.ToBatchEventResponse(commandResult))
}

// @Summary	Принять батч ивентов
// @Tags			event
// @Accept			json
// @Produce		json
// @Router			/api/v1/events/process/batch [post]
// @Security Bearer
// @Param			request	body		request.AcceptBatchEventRequest	true	"body"
// @Success		201		{object}	response.DecisionResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) acceptEventBatch(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)
	var data request.AcceptBatchEventRequest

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
	eventsBatch, err := data.ToAcceptBatchEventCommand(c.Request().Context())
	if err != nil {
		return h.handleError(log, err)
	}
	commandResult, err := h.eventService.ProcessBatchEvent(eventsBatch)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusCreated, mapper.ToBatchEventResponse(commandResult))
}

// @Summary	создать тип ивента
// @Tags			event
// @Accept			json
// @Produce		json
// @Router			/api/v1/events [post]
// @Security Bearer
// @Param			request	body		request.CreateEventTypeRequest	true	"body"
// @Success		201		{object}	response.EventTypeResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure 	409 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) crateEvent(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)
	var data request.CreateEventTypeRequest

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
	eventType := data.ToCreateEventTypeCommand(c.Request().Context())
	commandResult, err := h.eventService.CreateEventType(eventType)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusCreated, mapper.ToEventTypeResponse(commandResult.Result))
}

// @Summary	получить ивент по ключу
// @Tags			event
// @Accept			json
// @Produce		json
// @Router			/api/v1/events/{key} [get]
// @Security Bearer
// @Param		key  path string true "Event type key"
// @Success		200		{object}	response.EventTypeResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getEventTypeByKey(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)
	var data request.GetEventTypeByKeyRequest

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
	eventType := data.ToGetEventTypeByKeyQuery(c.Request().Context())
	commandResult, err := h.eventService.GetEventTypeByKey(eventType)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToEventTypeResponse(commandResult.Result))
}

// @Summary обновить тип ивента по ключу
// @Tags			event
// @Accept			json
// @Produce		json
// @Router			/api/v1/events/{key} [put]
// @Security Bearer
// @Param		key  path string true "Event type key"
// @Param			request	body		request.UpdateEventTypeRequest	true	"body"
// @Success		200		{object}	response.EventTypeResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure 	409 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) updateEventType(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)
	var data request.UpdateEventTypeRequest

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
	eventType := data.ToUpdateEventTypeCommand(c.Request().Context())
	commandResult, err := h.eventService.UpdateEventType(eventType)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToEventTypeResponse(commandResult.Result))
}

// @Summary заархивировать ивент по ключу
// @Tags			event
// @Accept			json
// @Produce		json
// @Router			/api/v1/events/{key} [delete]
// @Security Bearer
// @Param		key  path string true "Event type key"
// @Success		204
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) archiveEventTypeByKey(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)
	var data request.DeleteEventTypeByKeyRequest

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
	eventType := data.ToDeleteEventTypeByKeyCommand(c.Request().Context())
	err = h.eventService.ArchiveEventTypeByKey(eventType)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusNoContent, nil)
}

// @Summary	получить все типы ивентов
// @Tags			event
// @Accept			json
// @Produce		json
// @Router			/api/v1/events [get]
// @Security Bearer
// @Param       isArchived            query     bool     false  "архивирован ли имент" default(false)
// @Success		200		{object}	response.ListEventTypeResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getEventTypeList(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)
	var data request.GetListEventType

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
	eventType := data.ToGetListEventTypeQuery(c.Request().Context())
	commandResult, err := h.eventService.GetListEventTypeQuery(eventType)
	if err != nil {
		return h.handleError(log, err)
	}
	res := make([]response.EventTypeResponse, 0, len(commandResult.Result))
	for _, event := range commandResult.Result {
		res = append(res, mapper.ToEventTypeResponse(event))
	}
	return c.JSON(http.StatusOK, res)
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
