package mapper

import (
	"backend/internal/application/common"
	"backend/internal/transport/api/dto/response"
)

func ToNotificationResponse(notification *common.NotificationRuleResult) response.NotificationResponse {
	events := make([]string, 0, len(notification.Events))
	for _, event := range notification.Events {
		events = append(events, string(event))
	}
	filters := response.NotificationFilters{
		ExperimentIDs: nil,
		Severity:      notification.Filters.Severity,
		Environment:   notification.Filters.Environment,
		Metrics:       nil,
	}
	if notification.Filters.ExperimentIDs != nil {
		filters.ExperimentIDs = make([]string, 0, len(notification.Filters.ExperimentIDs))
		for _, id := range notification.Filters.ExperimentIDs {
			filters.ExperimentIDs = append(filters.ExperimentIDs, id.String())
		}
	}
	if notification.Filters.Metrics != nil {
		filters.Metrics = make([]string, 0, len(notification.Filters.Metrics))
		for _, id := range notification.Filters.Metrics {
			filters.Metrics = append(filters.Metrics, id.String())
		}
	}
	recipients := make([]response.Recipient, 0, len(notification.Recipients))
	for _, recipient := range notification.Recipients {
		recipients = append(recipients, response.Recipient{
			Identifier: recipient.Identifier,
			Type:       string(recipient.Type),
		})
	}
	rateLimit := response.RateLimit{
		MaxNotifications: notification.RateLimit.MaxNotifications,
		WindowSeconds:    notification.RateLimit.WindowSeconds,
	}
	return response.NotificationResponse{
		ID:          notification.ID.String(),
		UserID:      notification.UserID.String(),
		Name:        notification.Name,
		Description: notification.Description,
		Filters:     filters,
		Recipients:  recipients,
		Events:      events,
		RateLimit:   rateLimit,
		Priority:    notification.Priority,
		Enabled:     notification.Enabled,
		CreatedAt:   notification.CreatedAt,
		UpdatedAt:   notification.UpdatedAt,
	}
}
