package feature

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
	"backend/pkg/transport"
)

// @Summary	Получение флагов
// @Tags			flags
// @Accept			json
// @Produce		json
// @Router			/api/v1/flags [get]
// @Security Bearer
// @Param       page            query     int     false  "Номер страницы" default(0)
// @Param       size            query     int     false  "Размер страницы" default(20)
// @Success		200		{object}	response.ListFeatureResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		409		{object}	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getFeatures(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)

	var data request.GetAllFeatures

	if err := c.Bind(&data); err != nil {
		log.Errorf("bind data error: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, "bind data error")
	}

	if err := h.validator.Struct(data); err != nil {
		newerr := validate.ParseValidationError(err)
		log.Errorf("validate data error: %v", newerr)

		return echo.NewHTTPError(http.StatusUnprocessableEntity, newerr)
	}
	getAllUserCommand, err := data.ToGetAllFeatureQuery(c.Request().Context())
	if err != nil {
		return h.handleError(log, err)
	}
	commandResult, err := h.featureService.GetAllFeature(getAllUserCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToFeatureListResponse(commandResult.Result, commandResult.Total))
}

// @Summary	Получение флага  по айди
// @Tags			flags
// @Accept			json
// @Produce		json
// @Router			/api/v1/flags/{id} [get]
// @Security Bearer
// @Param		id  path string true "flag id "
// @Success		200		{object}	response.FeatureResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		409		{object}	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getFeatureByID(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)

	var data request.GetFeatureRequest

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
	getFeatureCommand, err := data.ToGetFeatureByIDQuery(c.Request().Context())
	if err != nil {
		return h.handleError(log, err)
	}
	commandResult, err := h.featureService.GetFeatureByID(getFeatureCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToFeatureResponse(commandResult.Result))
}

// @Summary	Апдейт флага  по айди
// @Tags			flags
// @Accept			json
// @Produce		json
// @Router			/api/v1/flags/{id} [patch]
// @Security Bearer
// @Param		id  path string true "flag id "
// @Param			request	body		request.UpdateFeatureRequest	true	"body"
// @Success		200		{object}	response.FeatureResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		409		{object}	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) updateFeatureByID(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)

	var data request.UpdateFeatureRequest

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
	updateFeatureCommand, err := data.ToUpdateFeatureDefaultValueCommand(c.Request().Context())
	if err != nil {
		return h.handleError(log, err)
	}
	commandResult, err := h.featureService.UpdateFeatureDefaultValue(updateFeatureCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToFeatureResponse(commandResult.Result))
}

// @Summary	Создание флага
// @Tags			flags
// @Accept			json
// @Produce		json
// @Router			/api/v1/flags [post]
// @Security Bearer
// @Param			request	body		request.CreateFeatureRequest	true	"body"
// @Success		201 	{object}	response.FeatureResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		409		{object}	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) createFeature(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)

	var data request.CreateFeatureRequest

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
	createFeatureCommand, err := data.ToCreateFeatureCommand(c.Request().Context())
	if err != nil {
		return h.handleError(log, err)
	}
	commandResult, err := h.featureService.CreateFeature(createFeatureCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusCreated, mapper.ToFeatureResponse(commandResult.Result))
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
