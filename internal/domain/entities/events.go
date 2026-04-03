package entities

import (
	"fmt"
	"net/mail"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type EventType string

const (
	EventTypeExposure   EventType  = "exposure"
	EventTypeConversion EventType  = "conversion"
	EventTypeAverage    EventType  = "average"
	EventTypeError      EventType  = "error"
	EventTypeLatency    EventType  = "latency"
	EventTypePercentile MetricType = "percentile"
)

type Event struct {
	EventUUID          uuid.UUID
	Key                string
	Name               string
	EventType          EventType
	Description        string
	DecideID           string
	ExperimentID       uuid.UUID
	VariantName        string
	UserID             string
	Timestamp          time.Time
	Attributed         bool
	RequiresExposure   bool
	RequiredProperties []string
	ValidationRules    map[string]string
	IsArchived         bool
	Properties         map[string]string
	IdempotencyKey     string
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

func NewEventType(
	key string,
	name string,
	description string,
	requiresExposure bool,
	requiredProperties []string,
	validationRules map[string]string,
) *Event {
	return &Event{
		Key:                key,
		Name:               name,
		Description:        description,
		RequiresExposure:   requiresExposure,
		RequiredProperties: requiredProperties,
		ValidationRules:    validationRules,
		IsArchived:         false,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}
}

func (e *Event) UpdateEventType(
	name string,
	description string,
	requiresExposure bool,
	requiredProperties []string,
	validationRules map[string]string,
) {
	e.Name = name
	e.Description = description
	e.RequiresExposure = requiresExposure
	e.RequiredProperties = requiredProperties
	e.ValidationRules = validationRules
	e.UpdatedAt = time.Now()
}

func (e *Event) Archive() {
	e.IsArchived = true
	e.UpdatedAt = time.Now()
}

func NewEvent(
	eventType EventType,
	decideID string,
	name string,
	experimentID uuid.UUID,
	variantName string,
	userID string,
	timestamp time.Time,
	properties map[string]string,
) (*Event, error) {
	switch eventType {
	case EventTypeLatency:
		if _, ok := properties["duration_ms"]; !ok {
			return nil, &DomainError{
				Message: "Missing 'duration_ms' property for latency event",
				Err:     ErrInvalidValue,
			}
		}
	case EventTypeError:
		if _, ok := properties["error_code"]; !ok {
			return nil, &DomainError{
				Message: "Missing 'error_code' property for error event",
				Err:     ErrInvalidValue,
			}
		}
	}
	return &Event{
		EventUUID:    uuid.New(),
		EventType:    eventType,
		DecideID:     decideID,
		Name:         name,
		ExperimentID: experimentID,
		VariantName:  variantName,
		UserID:       userID,
		Timestamp:    timestamp,
		Properties:   properties,
		CreatedAt:    time.Now(),
	}, nil
}

func (e *Event) GenerateIdempotencyKey() string {
	key := fmt.Sprintf("%s:%s:%s",
		e.EventType,
		e.UserID,
		e.ExperimentID,
	)

	e.IdempotencyKey = key
	return key
}

func (et *Event) ValidateProperties(props map[string]string) error {
	for _, required := range et.RequiredProperties {
		if _, ok := props[required]; !ok {
			return &DomainError{
				Message: fmt.Sprintf("Missing required property: %s", required),
				Err:     ErrInvalidValue,
			}
		}
	}

	for propName, rule := range et.ValidationRules {
		value, exists := props[propName]

		if !exists {
			continue
		}
		if err := et.validateValue(propName, value, rule); err != nil {
			return err
		}
	}

	return nil
}

func (et *Event) validateValue(propName, value, rule string) error {
	rules := strings.Split(rule, ",")

	for _, r := range rules {
		r = strings.TrimSpace(r)
		parts := strings.SplitN(r, ":", 2)
		ruleName := parts[0]
		var ruleParam string
		if len(parts) > 1 {
			ruleParam = parts[1]
		}

		switch ruleName {
		case "number":
			if _, err := strconv.ParseFloat(value, 64); err != nil {
				return &DomainError{
					Message: fmt.Sprintf("Property '%s' must be numeric, got: %s", propName, value),
					Err:     ErrInvalidValue,
				}
			}

		case "string":
			if value == "" {
				return &DomainError{
					Message: fmt.Sprintf("Property '%s' cannot be empty", propName),
					Err:     ErrInvalidValue,
				}
			}

		case "email":
			if _, err := mail.ParseAddress(value); err != nil {
				return &DomainError{
					Message: fmt.Sprintf("Property '%s' must be a valid email, got: %s", propName, value),
					Err:     ErrInvalidValue,
				}
			}

		case "url":
			if _, err := url.ParseRequestURI(value); err != nil {
				return &DomainError{
					Message: fmt.Sprintf("Property '%s' must be a valid URL, got: %s", propName, value),
					Err:     ErrInvalidValue,
				}
			}

		case "min":
			minValue, err := strconv.ParseFloat(ruleParam, 64)
			if err != nil {
				return &DomainError{
					Message: fmt.Sprintf("Invalid validation rule 'min' for property '%s'", propName),
					Err:     ErrInvalidValue,
				}
			}

			floatValue, err := strconv.ParseFloat(value, 64)
			if err != nil {
				return &DomainError{
					Message: fmt.Sprintf("Property '%s' must be numeric for 'min' validation", propName),
					Err:     ErrInvalidValue,
				}
			}

			if floatValue < minValue {
				return &DomainError{
					Message: fmt.Sprintf("Property '%s' must be at least %v, got: %v", propName, minValue, floatValue),
					Err:     ErrInvalidValue,
				}
			}

		case "max":
			maxValue, err := strconv.ParseFloat(ruleParam, 64)
			if err != nil {
				return &DomainError{
					Message: fmt.Sprintf("Invalid validation rule 'max' for property '%s'", propName),
					Err:     ErrInvalidValue,
				}
			}

			floatValue, err := strconv.ParseFloat(value, 64)
			if err != nil {
				return &DomainError{
					Message: fmt.Sprintf("Property '%s' must be numeric for 'max' validation", propName),
					Err:     ErrInvalidValue,
				}
			}

			if floatValue > maxValue {
				return &DomainError{
					Message: fmt.Sprintf("Property '%s' must be at most %v, got: %v", propName, maxValue, floatValue),
					Err:     ErrInvalidValue,
				}
			}

		case "gt":
			minLen, err := strconv.Atoi(ruleParam)
			if err != nil {
				return &DomainError{
					Message: fmt.Sprintf("Invalid validation rule 'gt' for property '%s'", propName),
					Err:     ErrInvalidValue,
				}
			}

			if len(value) < minLen {
				return &DomainError{
					Message: fmt.Sprintf("Property '%s' must be at least %d characters, got: %d", propName, minLen, len(value)),
					Err:     ErrInvalidValue,
				}
			}

		case "lt":
			maxLen, err := strconv.Atoi(ruleParam)
			if err != nil {
				return &DomainError{
					Message: fmt.Sprintf("Invalid validation rule 'lt' for property '%s'", propName),
					Err:     ErrInvalidValue,
				}
			}

			if len(value) > maxLen {
				return &DomainError{
					Message: fmt.Sprintf("Property '%s' must be at most %d characters, got: %d", propName, maxLen, len(value)),
					Err:     ErrInvalidValue,
				}
			}

		case "regex":
			pattern := ruleParam
			matched, err := regexp.MatchString(pattern, value)
			if err != nil {
				return &DomainError{
					Message: fmt.Sprintf("Invalid regex pattern for property '%s': %s", propName, pattern),
					Err:     ErrInvalidValue,
				}
			}

			if !matched {
				return &DomainError{
					Message: fmt.Sprintf("Property '%s' does not match required pattern", propName),
					Err:     ErrInvalidValue,
				}
			}

		case "enum":
			allowedValues := strings.Split(ruleParam, ";")
			found := false
			for _, allowed := range allowedValues {
				if strings.TrimSpace(allowed) == value {
					found = true
					break
				}
			}

			if !found {
				return &DomainError{
					Message: fmt.Sprintf("Property '%s' must be one of [%s], got: %s", propName, ruleParam, value),
					Err:     ErrInvalidValue,
				}
			}

		case "boolean":
			lower := strings.ToLower(value)
			if lower != "true" && lower != "false" && lower != "1" && lower != "0" {
				return &DomainError{
					Message: fmt.Sprintf("Property '%s' must be a boolean (true/false/1/0), got: %s", propName, value),
					Err:     ErrInvalidValue,
				}
			}

		case "date":
			if _, err := time.Parse(time.RFC3339, value); err != nil {
				return &DomainError{
					Message: fmt.Sprintf("Property '%s' must be a valid date (RFC3339 format), got: %s", propName, value),
					Err:     ErrInvalidValue,
				}
			}

		case "uuid":
			if _, err := uuid.Parse(value); err != nil {
				return &DomainError{
					Message: fmt.Sprintf("Property '%s' must be a valid UUID, got: %s", propName, value),
					Err:     ErrInvalidValue,
				}
			}

		default:
			return &DomainError{
				Message: fmt.Sprintf("Unknown property type '%s'", propName),
				Err:     ErrInvalidValue,
			}
		}
	}

	return nil
}
