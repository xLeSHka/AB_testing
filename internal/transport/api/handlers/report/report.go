package report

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

// @Summary	получить отчет
// @Tags			report
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/report [get]
// @Security Bearer
// @Param		id  path string true "experiment  id"
// @Param		start  query string true "period start"
// @Param		end  query string true "period start"
// @Param		interval  query string false "interval HOUR/DAY/WEEK/MONTH/YEAR" default(HOUR)
// @Param		interval_value  query string false "interval value" default(1)
// @Success		200		{object}	response.ReportResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getReport(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)
	var data request.GetReportRequest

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
	reportCommand, err := data.ToGenerateReportCommand(c.Request().Context())
	if err != nil {
		log.Errorf("create metric command error: %v", err)
		return h.handleError(log, err)
	}
	commandResult, err := h.reportService.GenerateReport(reportCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToReportResponse(commandResult.Report))
}

// @Summary	получить сегментированный отчет
// @Tags			report
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/report-segment [get]
// @Security Bearer
// @Param		id  path string true "experiment id"
// @Param		start  query string true "period start"
// @Param		end  query string true "period start"
// @Param		segment  query string true "period start"
// @Success		200		{object}	response.SegmentedReportResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getSegmentedReport(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)
	var data request.GetSegmentedReport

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
	command, err := data.ToGenerateSegmentedReportCommand(c.Request().Context())
	if err != nil {
		log.Errorf("get metric command error: %v", err)
		return h.handleError(log, err)
	}
	commandResult, err := h.reportService.GenerateReport(command)
	if err != nil {
		return h.handleError(log, err)
	}
	res := make([]response.SegmentReportResponse, 0, len(commandResult.SegmentedReport.Result))
	for _, result := range commandResult.SegmentedReport.Result {
		res = append(res, mapper.ToSegmentReportResponse(result))
	}
	return c.JSON(http.StatusOK, res)
}

// @Summary получить отчет по эксперименту
// @Tags			report
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/insight [get]
// @Security Bearer
// @Param		id  path string true "experiment id"
// @Param		start  query string true "period start"
// @Param		end  query string true "period start"
// @Success		200		{object}	response.InsightReportResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getInsight(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	id, _ := transport.ParseAuthHeader(c)
	var data request.GetInsightRequest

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
	command, err := data.ToGenerateInsightCommand(id, c.Request().Context())
	if err != nil {
		log.Errorf("update command command error: %v", err)
		return h.handleError(log, err)
	}
	commandResult, err := h.reportService.GenerateInsight(command)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToInsightReportResponse(commandResult.Result))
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
