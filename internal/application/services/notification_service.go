package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"

	"backend/internal/application/command"
	"backend/internal/application/common"
	mapper "backend/internal/application/mappers"
	"backend/internal/application/query"
	"backend/internal/domain/entities"
	"backend/internal/domain/repositories"
	"backend/internal/infra/config"
	"backend/internal/infra/logger"
)

type NotificationService struct {
	notifRepo repositories.NotificationRepository

	metricRepository repositories.MetricRepository
	experimentRepo   repositories.ExperimentRepository
	httpClient       *http.Client
	userRepository   repositories.UserRepository
	logger           *logger.Logger
	notifBackendURL  string
}

func NewNotificationService(
	notifRepo repositories.NotificationRepository,
	experimentRepo repositories.ExperimentRepository,
	metricRepo repositories.MetricRepository,
	userRepository repositories.UserRepository,
	logger *logger.Logger,
	config *config.Config,
) *NotificationService {
	return &NotificationService{
		notifRepo:        notifRepo,
		userRepository:   userRepository,
		experimentRepo:   experimentRepo,
		metricRepository: metricRepo,
		logger:           logger,
		notifBackendURL:  config.NotificationBackendURL,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (s *NotificationService) CreateRule(createRuleCommand *command.CreateRuleCommand) (*command.CreateRuleCommandResult, error) {
	lg := createRuleCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	notificationRule := entities.NewNotificationRule(
		createRuleCommand.UserID,
		createRuleCommand.Name,
		createRuleCommand.Description,
		createRuleCommand.Enabled,
		createRuleCommand.Events,
		createRuleCommand.Filters,
		createRuleCommand.Recipients,
		createRuleCommand.RateLimit,
		createRuleCommand.Priority,
	)
	err := s.notifRepo.CreateRule(createRuleCommand.Ctx, notificationRule)
	if err != nil {
		log.Errorf("Error creating rule: %v", err)
		return nil, err
	}
	result := &command.CreateRuleCommandResult{
		Result: mapper.NewNotificationRuleFromEntity(notificationRule),
	}
	return result, nil
}

func (s *NotificationService) GetRule(getRuleQuery *query.GetRuleByIDQuery) (*query.GetRuleByIDQueryResult, error) {
	lg := getRuleQuery.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	notificationRule, err := s.notifRepo.GetRuleByID(getRuleQuery.Ctx, getRuleQuery.ID, getRuleQuery.UserID)
	if err != nil {
		log.Errorf("Error getting rule: %v", err)
		return nil, err
	}
	return &query.GetRuleByIDQueryResult{
		Result: mapper.NewNotificationRuleFromEntity(notificationRule),
	}, nil
}

func (s *NotificationService) GetAllRules(getAllRulesQuery *query.GetAllRulesQuery) (*query.GetAllRulesQueryResult, error) {
	lg := getAllRulesQuery.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	if getAllRulesQuery.UserID != uuid.Nil {
		_, err := s.userRepository.GetByID(getAllRulesQuery.Ctx, getAllRulesQuery.UserID)
		if err != nil {
			log.Errorf("Error getting user: %v", err)
			return nil, err
		}
	}
	if getAllRulesQuery.ExperimentID != uuid.Nil {
		_, err := s.experimentRepo.GetByID(getAllRulesQuery.Ctx, getAllRulesQuery.ExperimentID)
		if err != nil {
			log.Errorf("Error getting experiment: %v", err)
			return nil, err
		}
	}
	if getAllRulesQuery.MetricID != uuid.Nil {
		_, err := s.metricRepository.GetByID(getAllRulesQuery.Ctx, getAllRulesQuery.MetricID, getAllRulesQuery.ExperimentID)
		if err != nil {
			log.Errorf("Error getting metric: %v", err)
			return nil, err
		}
	}
	notifRules, err := s.notifRepo.GetRules(getAllRulesQuery.Ctx, getAllRulesQuery.Enabled, getAllRulesQuery.Event, getAllRulesQuery.ExperimentID, getAllRulesQuery.Severity, getAllRulesQuery.MetricID, getAllRulesQuery.Environment)
	if err != nil {
		log.Errorf("Error getting all rules: %v", err)
		return nil, err
	}
	result := make([]*common.NotificationRuleResult, 0, len(notifRules))
	for _, notifRule := range notifRules {
		result = append(result, mapper.NewNotificationRuleFromEntity(notifRule))
	}
	return &query.GetAllRulesQueryResult{
		Result: result,
	}, nil
}

func (s *NotificationService) UpdateRule(updateNotification *command.UpdateNotificationRuleCommand) (*command.UpdateNotificationRuleCommandResult, error) {
	lg := updateNotification.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	notificationRule, err := s.notifRepo.GetRuleByID(updateNotification.Ctx, updateNotification.ID, updateNotification.UserID)
	if err != nil {
		log.Errorf("Error getting rule: %v", err)
		return nil, err
	}

	notificationRule.Update(
		updateNotification.Name,
		updateNotification.Description,
		updateNotification.Enabled,
		updateNotification.Events,
		updateNotification.Filters,
		updateNotification.Recipients,
		updateNotification.RateLimit,
		updateNotification.Priority,
	)
	err = s.notifRepo.UpdateRule(updateNotification.Ctx, notificationRule)
	if err != nil {
		log.Errorf("Error updating rule: %v", err)
		return nil, err
	}
	result := &command.UpdateNotificationRuleCommandResult{
		Result: mapper.NewNotificationRuleFromEntity(notificationRule),
	}
	return result, nil
}

func (s *NotificationService) DeleteRule(deleteNotificationCommand *command.DeleteNotificationRuleCommand) error {
	lg := deleteNotificationCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	user, err := s.userRepository.GetByID(deleteNotificationCommand.Ctx, deleteNotificationCommand.UserID)
	if err != nil {
		log.Errorf("Error getting user: %v", err)
		return err
	}
	err = s.notifRepo.DeleteRule(deleteNotificationCommand.Ctx, deleteNotificationCommand.ID, user.ID)
	if err != nil {
		log.Errorf("Error deleting rule: %v", err)
		return err
	}
	return nil
}

func (s *NotificationService) SendNotification(sendNotificationCommand *command.SendNotificationCommand) error {
	lg := sendNotificationCommand.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	payload := map[string]interface{}{
		"experiment_id":   sendNotificationCommand.ExperimentID,
		"user_id":         sendNotificationCommand.UserID,
		"metric_id":       sendNotificationCommand.MetricID,
		"experiment_name": sendNotificationCommand.ExperimentName,
		"event":           sendNotificationCommand.Event,
		"environment":     sendNotificationCommand.Environment,
		"severity":        sendNotificationCommand.Severity,
		"message":         sendNotificationCommand.Message,
		"details":         sendNotificationCommand.Details,
		"timestamp":       sendNotificationCommand.Timestamp,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		log.Errorf("SendNotification: marshal payload: %v", err)
		return fmt.Errorf("notification: marshal: %w", err)
	}

	url := s.notifBackendURL + "/api/v1/notifications/accept"
	req, err := http.NewRequestWithContext(
		sendNotificationCommand.Ctx,
		http.MethodPost,
		url,
		bytes.NewReader(body),
	)
	if err != nil {
		log.Errorf("SendNotification: create request: %v", err)
		return fmt.Errorf("notification: create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		log.Errorf("SendNotification: do request: %v", err)
		return fmt.Errorf("notification: do request: %w", err)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			log.Warnf("SendNotification: close body: %v", closeErr)
		}
	}()

	if resp.StatusCode >= http.StatusBadRequest {
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			log.Errorf("SendNotification: read response body: %v", err)
			return fmt.Errorf("notification: read response body: %w", err)
		}
		log.Errorf("SendNotification: bad status %d: %s", resp.StatusCode, string(respBody))
		return fmt.Errorf("notification: upstream returned %d: %s", resp.StatusCode, string(respBody))
	}

	log.Infof("SendNotification: sent event=%s experiment=%s severity=%s",
		sendNotificationCommand.Event,
		sendNotificationCommand.ExperimentID,
		sendNotificationCommand.Severity,
	)
	return nil
}
