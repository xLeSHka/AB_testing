package notification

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

// @Summary	создать правило уведомлений
// @Tags			notification
// @Accept			json
// @Produce		json
// @Router			/api/v1/notifications [post]
// @Security Bearer
// @Param			request	body		request.CreateNotificationRequest	true	"body"
// @Success		201	{object}	response.NotificationResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) createNotificationRule(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	id, _ := transport.ParseAuthHeader(c)
	var data request.CreateNotificationRequest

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
	notificationCommand, err := data.ToCreateNotificationCommand(id, c.Request().Context())
	if err != nil {
		log.Errorf("create notification command error: %v", err)
		return h.handleError(log, err)
	}
	commandResult, err := h.notificationService.CreateRule(notificationCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusCreated, mapper.ToNotificationResponse(commandResult.Result))
}

// @Summary	получить правило уведомлений по айди
// @Tags			notification
// @Accept			json
// @Produce		json
// @Router			/api/v1/notifications/{notificationId} [get]
// @Security Bearer
// @Param		notificationId  path string true "Notification id"
// @Success		200		{object}	response.NotificationResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getNotificationRuleByID(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	id, _ := transport.ParseAuthHeader(c)
	var data request.GetNotificationByIDRequest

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
	command, err := data.ToGetNotificationByIDQuery(id, c.Request().Context())
	if err != nil {
		log.Errorf("get notification command error: %v", err)
		return h.handleError(log, err)
	}
	commandResult, err := h.notificationService.GetRule(command)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToNotificationResponse(commandResult.Result))
}

// @Summary patch обновления правила уведомления
// @Tags			notification
// @Accept			json
// @Produce		json
// @Router			/api/v1/notifications/{notificationId} [patch]
// @Security Bearer
// @Param		notificationId  path string true "Notification id"
// @Param			request	body		request.UpdateNotificationRequest	true	"body"
// @Success		200		{object}	response.NotificationResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) updateNotificationRule(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	id, _ := transport.ParseAuthHeader(c)
	var data request.UpdateNotificationRequest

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
	notification, err := data.ToUpdateNotificationCommand(id, c.Request().Context())
	if err != nil {
		log.Errorf("update notification command error: %v", err)
		return h.handleError(log, err)
	}
	commandResult, err := h.notificationService.UpdateRule(notification)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToNotificationResponse(commandResult.Result))
}

// @Summary удалить правило уведомления
// @Tags			notification
// @Accept			json
// @Produce		json
// @Router			/api/v1/notifications/{notificationId} [delete]
// @Security Bearer
// @Param		notificationId  path string true "Notification id"
// @Success		204
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) deleteNotificationRule(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	id, _ := transport.ParseAuthHeader(c)
	var data request.DeleteNotificationRequest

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
	notification, err := data.ToDeleteNotificationCommand(id, c.Request().Context())
	if err != nil {
		log.Errorf("delete notification command error: %v", err)
		return h.handleError(log, err)
	}
	err = h.notificationService.DeleteRule(notification)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusNoContent, nil)
}

// @Summary	получить все правила уведомления
// @Tags			notification
// @Accept			json
// @Produce		json
// @Router			/api/v1/notifications [get]
// @Security Bearer
// @Param			request	body		request.GetListNotificationsRequest	true	"body"
// @Success		200		{object}	response.ListNotificationsResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getNotificationRules(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	id, _ := transport.ParseAuthHeader(c)
	var data request.GetListNotificationsRequest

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
	notification, err := data.ToGetAllNotificationsQuery(id, c.Request().Context())
	if err != nil {
		log.Errorf("get notification list error: %v", err)
		return h.handleError(log, err)
	}
	commandResult, err := h.notificationService.GetAllRules(notification)
	if err != nil {
		return h.handleError(log, err)
	}
	res := make([]response.NotificationResponse, 0, len(commandResult.Result))
	for _, event := range commandResult.Result {
		res = append(res, mapper.ToNotificationResponse(event))
	}
	return c.JSON(http.StatusOK, response.ListNotificationsResponse{
		Notifications: res,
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
