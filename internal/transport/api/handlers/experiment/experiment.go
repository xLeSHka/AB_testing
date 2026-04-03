package experiment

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

// @Summary	Получение экпериментов
// @Tags			experiments
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments [get]
// @Security Bearer
// @Param       page            query     int     false  "Номер страницы" default(0)
// @Param       size            query     int     false  "Размер страницы" default(20)
// @Param       status            query     string     false  "статус эксперимента"
// @Success		200		{object}	response.ListExperimentResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getExperiments(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)

	var data request.GetAllExperiments

	if err := c.Bind(&data); err != nil {
		log.Errorf("bind data error: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, "bind data error")
	}

	if err := h.validator.Struct(data); err != nil {
		newerr := validate.ParseValidationError(err)
		log.Errorf("validate data error: %v", newerr)

		return echo.NewHTTPError(http.StatusUnprocessableEntity, newerr)
	}
	getAllUserCommand, err := data.ToGetAllExperimentQuery(c.Request().Context())
	if err != nil {
		return h.handleError(log, err)
	}
	commandResult, err := h.experimentService.GetAllExperiments(getAllUserCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToExperimentListResponse(commandResult.Result, commandResult.Total))
}

// @Summary	Получение эксперимента  по айди
// @Tags			experiments
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id} [get]
// @Security Bearer
// @Param		id  path string true "experiment id"
// @Success		200		{object}	response.ExperimentResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getExperimentByID(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)

	var data request.GetExperimentRequest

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
	getExperimentCommand, err := data.ToGetExperimentByIDQuery(c.Request().Context())
	if err != nil {
		return h.handleError(log, err)
	}
	commandResult, err := h.experimentService.GetExperimentById(getExperimentCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	log.Infof("%v", commandResult)
	return c.JSON(http.StatusOK, mapper.ToExperimentResponse(commandResult.Result))
}

// @Summary	Получение версий эксперимента
// @Tags			experiments
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/versions [get]
// @Security Bearer
// @Param		id  path string true "experiment id"
// @Param       changedBy            query     string     false  "кем изменено"
// @Success		200		{object}	response.ListExperimentVersionsRequest
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getExperimentVersions(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)

	var data request.GetAllExperimentVersionsRequest

	if err := c.Bind(&data); err != nil {
		log.Errorf("bind data error: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, "bind data error")
	}

	if err := h.validator.Struct(data); err != nil {
		newerr := validate.ParseValidationError(err)
		log.Errorf("validate data error: %v", newerr)

		return echo.NewHTTPError(http.StatusUnprocessableEntity, newerr)
	}
	getAllUserCommand, err := data.ToGetAllExperimentVersionsQuery(c.Request().Context())
	if err != nil {
		return h.handleError(log, err)
	}
	commandResult, err := h.experimentService.GetAllExperimentVersions(getAllUserCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	log.Infof("%#v %#v", commandResult.Results[0], commandResult.Results[1])
	return c.JSON(http.StatusOK, mapper.ToExperimentVersionListResponse(commandResult.Results))
}

// @Summary	Получение версии эксперимента по айди
// @Tags			experiments
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/versions/{verId} [get]
// @Security Bearer
// @Param		id  path string true "experiment id"
// @Param		verId  path string true "version version id"
// @Success		200		{object}	response.ExperimentVersionResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getExperimentVersionByID(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)

	var data request.GetExperimentVersionsRequest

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
	getExperimentCommand, err := data.ToGetExperimentVersionByIDQuery(c.Request().Context())
	if err != nil {
		return h.handleError(log, err)
	}
	commandResult, err := h.experimentService.GetExperimentVersionById(getExperimentCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	log.Infof("%#v", commandResult)
	return c.JSON(http.StatusOK, mapper.ToExperimentVersionResponse(commandResult.Result))
}

// @Summary	Поменять соль
// @Tags			experiments
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/salt [patch]
// @Security Bearer
// @Param		id  path string true "experiment  id"
// @Param			request	body		request.UpdateExperimentSaltRequest	true	"body"
// @Success		200		{object}	response.ExperimentResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) updateExperimentSalt(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	id, _ := transport.ParseAuthHeader(c)
	var data request.UpdateExperimentSaltRequest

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
	updateExperimentCommand, err := data.ToUpdateExperimentSaltCommand(id, c.Request().Context())
	if err != nil {
		return h.handleError(log, err)
	}
	commandResult, err := h.experimentService.UpdateExperimentSalt(updateExperimentCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	if err = h.notificationService.SendNotification(&command.SendNotificationCommand{
		Ctx:            c.Request().Context(),
		ExperimentID:   commandResult.Result.ID,
		ExperimentName: commandResult.Result.Name,
		Event:          entities.EventExperimentUpdated,
		Severity:       "low",
		Message:        fmt.Sprintf("Experiment Salt Updated %s by %s", commandResult.Result.Name, id),
		Environment:    "experiment",
		Details:        nil,
		Timestamp:      time.Now(),
	}); err != nil {
		log.Errorf("send notification error: %v", err)
	}
	return c.JSON(http.StatusOK, mapper.ToExperimentResponse(commandResult.Result))
}

// @Summary	Поменять статус
// @Tags			experiments
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/status [patch]
// @Security Bearer
// @Param		id  path string true "experiment  id"
// @Param			request	body		request.UpdateExperimentStatusRequest	true	"body"
// @Success		200		{object}	response.ExperimentResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) updateExperimentStatus(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	id, _ := transport.ParseAuthHeader(c)
	var data request.UpdateExperimentStatusRequest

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
	updateExperimentCommand, err := data.ToUpdateExperimentStatusCommand(id, c.Request().Context())
	if err != nil {
		return h.handleError(log, err)
	}
	commandResult, err := h.experimentService.UpdateExperimentStatus(updateExperimentCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	if err = h.notificationService.SendNotification(&command.SendNotificationCommand{
		Ctx:            c.Request().Context(),
		ExperimentID:   commandResult.Result.ID,
		ExperimentName: commandResult.Result.Name,
		Event:          entities.EventExperimentUpdatedStatus,
		Severity:       "low",
		Message:        fmt.Sprintf("Experiment Status Updated %s by %s", commandResult.Result.Status, id),
		Environment:    "experiment",
		Details: map[string]interface{}{
			"status":   commandResult.Result.Status.String(),
			"owner_id": commandResult.Result.OwnerID.String(),
		},
		Timestamp: time.Now(),
	}); err != nil {
		log.Errorf("send notification error: %v", err)
	}
	return c.JSON(http.StatusOK, mapper.ToExperimentResponse(commandResult.Result))
}

// @Summary	Создать решение по поводу эксперимента
// @Tags			experiments
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id}/review [post]
// @Security Bearer
// @Param		id  path string true "experiment  id"
// @Param			request	body		request.CreateDecisionRequest	true	"body"
// @Success		201		{object}	response.DecisionResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure		403		{object}	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		409		{object}	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) createReview(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	id, role := transport.ParseAuthHeader(c)
	var data request.CreateDecisionRequest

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
	createDecisionCommand, err := data.ToCreateDecisionCommand(id, entities.UserRole(role), c.Request().Context())
	if err != nil {
		return h.handleError(log, err)
	}
	commandResult, err := h.approvalGroupService.CreateDecision(createDecisionCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	if err = h.notificationService.SendNotification(&command.SendNotificationCommand{
		Ctx:          c.Request().Context(),
		ExperimentID: commandResult.Result.ExperimentID,
		Event:        entities.EventExperimentReview,
		Severity:     "low",
		Message:      fmt.Sprintf("Experiment review created by %s, decision: %s", commandResult.Result.ApproverID.String(), commandResult.Result.Decision),
		Environment:  "experiment",
		Details: map[string]interface{}{
			"reviewed_by": commandResult.Result.ApproverID.String(),
			"decision":    commandResult.Result.Decision.String(),
			"comment":     commandResult.Result.Comment,
		},
		Timestamp: time.Now(),
	}); err != nil {
		log.Errorf("send notification error: %v", err)
	}
	return c.JSON(http.StatusCreated, mapper.ToDecisionResponse(commandResult.Result))
}

// @Summary	Получить решение по показу
// @Tags			experiments
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/decide [post]
// @Security Bearer
// @Param			request	body		request.GetRuntimeDecideRequest	true	"body"
// @Success		200		{object}	response.RuntimeDecideResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure		403		{object}	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getRuntimeDecide(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)
	var data request.GetRuntimeDecideRequest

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
	getRuntimeDecide, err := data.ToGetRuntimeDecideQuery(c.Request().Context())
	if err != nil {
		return h.handleError(log, err)
	}
	commandResult, err := h.experimentService.GetRuntimeDecide(getRuntimeDecide)
	if err != nil {
		return h.handleError(log, err)
	}
	res := &response.ListRuntimeDecidesRequest{
		Results: make([]response.RuntimeDecideResponse, 0, len(commandResult.Results)),
	}
	for _, result := range commandResult.Results {
		res.Results = append(res.Results, mapper.ToRuntimeDecideResponse(result))
	}
	return c.JSON(http.StatusOK, res)
}

// @Summary	Апдейт эксперимента  по айди
// @Tags			experiments
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/{id} [patch]
// @Security Bearer
// @Param		id  path string true "experiment  id"
// @Param			request	body		request.UpdateExperimentRequest	true	"body"
// @Success		200		{object}	response.ExperimentResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure		403		{object}	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		409		{object}	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) updateExperimentByID(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	id, _ := transport.ParseAuthHeader(c)

	var data request.UpdateExperimentRequest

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
	updateExperimentCommand, err := data.ToUpdateExperimentCommand(id, c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, err)
	}
	commandResult, err := h.experimentService.UpdateExperiment(updateExperimentCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	log.Infof("%v", commandResult)
	if err = h.notificationService.SendNotification(&command.SendNotificationCommand{
		Ctx:          c.Request().Context(),
		ExperimentID: commandResult.Result.ID,
		Event:        entities.EventExperimentUpdated,
		Severity:     "low",
		Message:      fmt.Sprintf("Experiment Updated %s by %s", commandResult.Result.Name, id),
		Environment:  "experiment",
		Details: map[string]interface{}{
			"owner_id": commandResult.Result.OwnerID.String(),
		},
		Timestamp: time.Now(),
	}); err != nil {
		log.Errorf("send notification error: %v", err)
	}
	return c.JSON(http.StatusOK, mapper.ToExperimentResponse(commandResult.Result))
}

// @Summary	Создание эксперимента
// @Tags			experiments
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments [post]
// @Security Bearer
// @Param			request	body		request.CreateExperimentRequest	true	"body"
// @Success		201		{object}	response.ExperimentResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure		403		{object}	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		409		{object}	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) createExperiment(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	id, _ := transport.ParseAuthHeader(c)

	var data request.CreateExperimentRequest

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
	createExperimentCommand, err := data.ToCreateExperimentCommand(id, c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, err)
	}
	commandResult, err := h.experimentService.CreateExperiment(createExperimentCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	if err = h.notificationService.SendNotification(&command.SendNotificationCommand{
		Ctx:          c.Request().Context(),
		ExperimentID: commandResult.Result.ID,
		Event:        entities.EventExperimentCreated,
		Severity:     "low",
		Message:      fmt.Sprintf("Experiment %s created by %s", commandResult.Result.Name, id),
		Environment:  "experiment",
		Details:      nil,
		Timestamp:    time.Now(),
	}); err != nil {
		log.Errorf("send notification error: %v", err)
	}
	return c.JSON(http.StatusCreated, mapper.ToExperimentResponse(commandResult.Result))
}

// @Summary	Получение правил таргетинга
// @Tags			experiments
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/targeting [get]
// @Security Bearer
// @Success		200		{object}	response.GetTargetingFieldsResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure		403		{object}	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getTargetingFields(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)
	commandResult, err := h.experimentService.GetTargetingFields(c.Request().Context())
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToTargetingFieldResponse(commandResult.Results))
}

// @Summary	Создание правил таргетинга
// @Tags			experiments
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/targeting [post]
// @Security Bearer
// @Param			request	body		request.AddTargetingFieldsRequest	true	"body"
// @Success		201		{object}	response.GetTargetingFieldsResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		409		{object}	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) addTargetingFields(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)

	var data request.AddTargetingFieldsRequest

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
	addTargetingFields, err := data.ToAddTargetingFieldCommand(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, err)
	}
	commandResult, err := h.experimentService.AddTargetingField(addTargetingFields)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusCreated, mapper.ToTargetingFieldResponse(commandResult.Results))
}

// @Summary	Удаление правил таргетинга
// @Tags			experiments
// @Accept			json
// @Produce		json
// @Router			/api/v1/experiments/targeting [delete]
// @Security Bearer
// @Param			request	body		request.RemoveTargetingFieldsRequest	true	"body"
// @Success		204
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		409		{object}	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) removeTargetingFields(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_, _ = transport.ParseAuthHeader(c)

	var data request.RemoveTargetingFieldsRequest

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
	removeTargetingFields, err := data.ToRemoveTargetingFields(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, err)
	}
	_, err = h.experimentService.RemoveTargetingField(removeTargetingFields)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusNoContent, nil)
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
