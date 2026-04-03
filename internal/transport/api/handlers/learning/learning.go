package learning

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

// @Summary	создать лернинг
// @Tags			learning
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/learnings [post]
// @Security Bearer
// @Param		id  path string true "experiment  id"
// @Param			request	body		request.CreateLearningRequest	true	"body"
// @Success		201		{object}	response.LearningResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) createLearning(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	id, _ := transport.ParseAuthHeader(c)
	var data request.CreateLearningRequest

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
	learningCommand, err := data.ToCreateLearningCommand(id, c.Request().Context())
	if err != nil {
		log.Errorf("create learning command error: %v", err)
		return h.handleError(log, err)
	}
	commandResult, err := h.learningService.CreateLearning(learningCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusCreated, mapper.ToLearningResponse(commandResult.Result))
}

// @Summary	получить похожие по айди
// @Tags			learning
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/learnings/similar [get]
// @Security Bearer
// @Param		id  path string true "experiment id"
// @Param       limit            query     string     false  "лимит похожих экспериментов" default(5)
// @Success		200		{object}	response.ListLearningResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) findSimilar(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)
	var data request.GetSimilarRequest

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
	command, err := data.ToFindSimilarQuery(c.Request().Context())
	if err != nil {
		log.Errorf("get learning command error: %v", err)
		return h.handleError(log, err)
	}
	commandResult, err := h.learningService.FindSimilar(command)
	if err != nil {
		return h.handleError(log, err)
	}
	res := make([]response.LearningResponse, 0, len(commandResult.Result))
	for _, learning := range commandResult.Result {
		res = append(res, mapper.ToLearningResponse(learning))
	}
	return c.JSON(http.StatusOK, response.ListLearningResponse{
		Learnings: res,
	})
}

// @Summary обновить лернинг
// @Tags			learning
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/learnings [put]
// @Security Bearer
// @Param		id  path string true "experiment id"
// @Param			request	body		request.UpdateLearningRequest	true	"body"
// @Success		200		{object}	response.LearningResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) updateLearning(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	id, _ := transport.ParseAuthHeader(c)
	var data request.UpdateLearningRequest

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
	learning, err := data.ToUpdateLearningCommand(id, c.Request().Context())
	if err != nil {
		log.Errorf("update learning command error: %v", err)
		return h.handleError(log, err)
	}
	commandResult, err := h.learningService.Update(learning)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToLearningResponse(commandResult.Result))
}

// @Summary	получить лернинг эксперимента
// @Tags			learning
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/learnings [get]
// @Security Bearer
// @Param		id  path string true "experiment id"
// @Success		200		{object}	response.LearningResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getLearning(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)
	var data request.GetLearningRequest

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
	learning, err := data.ToGetLearningByIDQuery(c.Request().Context())
	if err != nil {
		log.Errorf("get learning list error: %v", err)
		return h.handleError(log, err)
	}
	commandResult, err := h.learningService.GetByExperimentID(learning)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToLearningResponse(commandResult.Result))
}

// @Summary	получить версию
// @Tags			learning
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/learnings/versions/{verId} [get]
// @Security Bearer
// @Param		id  path string true "experiment id"
// @Param		verId  path string true "version id"
// @Success		200		{object}	response.LearningVersionResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getLearningVersion(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)
	var data request.GetLearningVersionRequest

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
	learning, err := data.ToGetLearningVersionByID(c.Request().Context())
	if err != nil {
		log.Errorf("get learning list error: %v", err)
		return h.handleError(log, err)
	}
	commandResult, err := h.learningService.GetVersion(learning)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToLearningVersionResponse(commandResult.Result))
}

// @Summary	получить версии обучения
// @Tags			learning
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/learnings/versions [get]
// @Security Bearer
// @Param		id  path string true "experiment id"
// @Param		changedBy  query string false "changedBy"
// @Success		200		{object}	response.ListLearningVersionsResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getAllLearningVersion(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)
	var data request.GetAllVersionsByExperimentIDRequest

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
	learning, err := data.ToGetAllLearningVersionByExperimentID(c.Request().Context())
	if err != nil {
		log.Errorf("get learning list error: %v", err)
		return h.handleError(log, err)
	}
	commandResult, err := h.learningService.GetLearningVersions(learning)
	if err != nil {
		return h.handleError(log, err)
	}
	res := make([]response.LearningVersionResponse, 0, len(commandResult.Result))
	for _, v := range commandResult.Result {
		res = append(res, mapper.ToLearningVersionResponse(v))
	}
	return c.JSON(http.StatusOK, &response.ListLearningVersionsResponse{
		Versions: res,
		Total:    commandResult.Total,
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
