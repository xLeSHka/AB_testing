package response

import (
	"time"
)

type NotificationResponse struct {
	ID          string              `json:"id"`
	UserID      string              `json:"userId"`
	Name        string              `json:"name"`
	Description string              `json:"description,omitempty"`
	Enabled     bool                `json:"enabled"`
	Events      []string            `json:"events"`
	Filters     NotificationFilters `json:"filters"`
	Recipients  []Recipient         `json:"recipients,omitempty"`
	RateLimit   RateLimit           `json:"rate_limit"`
	Priority    int                 `json:"priority"`
	CreatedAt   time.Time           `json:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at"`
}
type NotificationFilters struct {
	ExperimentIDs []string `json:"experiment_ids,omitempty"`
	Severity      []string `json:"severity,omitempty"`
	Environment   []string `json:"environment,omitempty"`
	Metrics       []string `json:"metrics,omitempty"`
}
type RateLimit struct {
	MaxNotifications int `json:"max_notifications"`
	WindowSeconds    int `json:"window_seconds"`
}
type Recipient struct {
	Type       string `json:"type"`
	Identifier string `json:"identifier"`
}
type ListNotificationsResponse struct {
	Notifications []NotificationResponse `json:"notifications"`
}
