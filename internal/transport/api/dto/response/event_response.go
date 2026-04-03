package response

import "time"

type EventResponse struct {
	Accepted   int               `json:"accepted"`
	Duplicates int               `json:"duplicates"`
	Errors     map[string]string `json:"errors"`
}
type EventTypeResponse struct {
	Key                string            `json:"key"`
	Name               string            `json:"name"`
	Description        string            `json:"description"`
	RequiresExposure   bool              `json:"requires_exposure"`
	RequiredProperties []string          `json:"required_properties"`
	ValidationRules    map[string]string `json:"validation_rules"`
	IsArchived         bool              `json:"is_archived"`
	CreatedAt          time.Time         `json:"created_at"`
	UpdatedAt          time.Time         `json:"updated_at"`
}
type ListEventTypeResponse struct {
	Events []EventTypeResponse `json:"events"`
}
