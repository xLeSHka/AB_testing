package common

import "time"

type EventTypeResult struct {
	Key                string
	Name               string
	Description        string
	RequiresExposure   bool
	RequiredProperties []string
	ValidationRules    map[string]string
	IsArchived         bool
	CreatedAt          time.Time
	UpdatedAt          time.Time
}
