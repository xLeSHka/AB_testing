package metric

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"

	"backend/internal/application/command"
	"backend/internal/domain/entities"
	"backend/internal/infra/logger"
	"backend/internal/infra/validate"
	"backend/internal/transport/api/dto/mapper"
	"backend/internal/transport/api/dto/request"
	"backend/internal/transport/api/dto/response"
	"backend/pkg/transport"
)

// @Summary	создать метрику
// @Tags			metric
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/metrics [post]
// @Security Bearer
// @Param		id  path string true "experiment  id"
// @Param			request	body		request.CreateMetricRequest	true	"body"
// @Success		201		{object}	response.MetricResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) createMetric(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	id, _ := transport.ParseAuthHeader(c)
	var data request.CreateMetricRequest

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
	metricCommand, err := data.ToCreateMetricCommand(c.Request().Context())
	if err != nil {
		log.Errorf("create metric command error: %v", err)
		return h.handleError(log, err)
	}
	commandResult, err := h.metricService.CreateMetric(metricCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	if err = h.notificationService.SendNotification(&command.SendNotificationCommand{
		Ctx:         c.Request().Context(),
		MetricID:    commandResult.Result.ID,
		Event:       entities.EventMetricCreated,
		Severity:    "low",
		Message:     fmt.Sprintf("Metric %s created by %s", commandResult.Result.Name, id),
		Environment: "metric",
		Details:     nil,
		Timestamp:   time.Now(),
	}); err != nil {
		log.Errorf("send notification error: %v", err)
	}
	return c.JSON(http.StatusCreated, mapper.ToMetricResponse(commandResult.Result))
}

// @Summary	получить метрику по ключу
// @Tags			metric
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/metrics/{metricId} [get]
// @Security Bearer
// @Param		id  path string true "experiment id"
// @Param		metricId  path string true "Metric id"
// @Success		200		{object}	response.MetricResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getMetricByID(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)
	var data request.GetMetricByIDRequest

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
	command, err := data.ToGetMetricByIDQuery(c.Request().Context())
	if err != nil {
		log.Errorf("get metric command error: %v", err)
		return h.handleError(log, err)
	}
	commandResult, err := h.metricService.GetMetricByID(command)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToMetricResponse(commandResult.Result))
}

// @Summary обновить метрику по айди
// @Tags			metric
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/metrics/{metricId} [put]
// @Security Bearer
// @Param		id  path string true "experiment id"
// @Param		metricId  path string true "Metric id"
// @Param			request	body		request.UpdateMetricRequest	true	"body"
// @Success		200		{object}	response.MetricResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) updateMetric(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	id, _ := transport.ParseAuthHeader(c)
	var data request.UpdateMetricRequest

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
	metric, err := data.ToUpdateMetricCommand(c.Request().Context())
	if err != nil {
		log.Errorf("update metric command error: %v", err)
		return h.handleError(log, err)
	}
	commandResult, err := h.metricService.UpdateMetric(metric)
	if err != nil {
		return h.handleError(log, err)
	}
	if err = h.notificationService.SendNotification(&command.SendNotificationCommand{
		Ctx:         c.Request().Context(),
		MetricID:    commandResult.Result.ID,
		Event:       entities.EventMetricUpdated,
		Severity:    "low",
		Message:     fmt.Sprintf("Metric %s updated by %s", commandResult.Result.Name, id),
		Environment: "metric",
		Details:     nil,
		Timestamp:   time.Now(),
	}); err != nil {
		log.Errorf("send notification error: %v", err)
	}
	return c.JSON(http.StatusOK, mapper.ToMetricResponse(commandResult.Result))
}

// @Summary	получить все метрики эксперимента
// @Tags			metric
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/metrics [get]
// @Security Bearer
// @Param		id  path string true "experiment id"
// @Success		200		{object}	response.ListMetricsResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getMetricList(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)
	var data request.GetListMetricsRequest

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
	metric, err := data.ToGetAllMetricsQuery(c.Request().Context())
	if err != nil {
		log.Errorf("get metric list error: %v", err)
		return h.handleError(log, err)
	}
	commandResult, err := h.metricService.GetMetricsByExperiment(metric)
	if err != nil {
		return h.handleError(log, err)
	}
	res := make([]response.MetricResponse, 0, len(commandResult.Result))
	for _, event := range commandResult.Result {
		res = append(res, mapper.ToMetricResponse(event))
	}
	return c.JSON(http.StatusOK, response.ListMetricsResponse{
		Metrics: res,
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
