package entities

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type ValueType string

const (
	FeatureTypeBool   ValueType = "bool"
	FeatureTypeString ValueType = "string"
	FeatureTypeNumber ValueType = "number"
	FeatureTypeJSON   ValueType = "json"
)

var FeatureTypes = map[ValueType]ValueType{
	FeatureTypeBool:   FeatureTypeBool,
	FeatureTypeString: FeatureTypeString,
	FeatureTypeNumber: FeatureTypeNumber,
	FeatureTypeJSON:   FeatureTypeJSON,
}

type Feature struct {
	ID           uuid.UUID   `json:"id" msgpack:"id"`
	Key          string      `json:"key" msgpack:"key"`
	Description  string      `json:"description" msgpack:"description"`
	ValueType    ValueType   `json:"value_type" msgpack:"value_type"`
	DefaultValue interface{} `json:"default_value" msgpack:"default_value"`
	CreatedAt    time.Time   `json:"created_at" msgpack:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at" msgpack:"updated_at"`
}

func NewFeature(key, description string, valueType ValueType, defaultValue interface{}) (*Feature, error) {
	if key == "" {
		return nil, &DomainError{
			Err:     ErrInvalidValue,
			Message: "feature key must not be empty",
		}
	}
	if err := validateValueType(valueType, defaultValue); err != nil {
		return nil, err
	}
	return &Feature{
		ID:           uuid.New(),
		Key:          key,
		Description:  description,
		ValueType:    valueType,
		DefaultValue: defaultValue,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}, nil
}

func (f *Feature) UpdateDefaultValue(value interface{}) error {
	if err := validateValueType(f.ValueType, value); err != nil {
		return err
	}
	f.DefaultValue = value
	f.UpdatedAt = time.Now()
	return nil
}

func validateValueType(valueType ValueType, defaultValue interface{}) error {
	switch valueType {
	case FeatureTypeBool:
		if _, ok := defaultValue.(bool); !ok {
			return &DomainError{
				Err:     ErrInvalidValue,
				Message: "value type must be bool",
			}
		}
	case FeatureTypeString:
		if _, ok := defaultValue.(string); !ok {
			return &DomainError{
				Err:     ErrInvalidValue,
				Message: "value type must be string",
			}
		}
	case FeatureTypeNumber:
		switch defaultValue.(type) {
		case int, int8, int16, int32, int64, float32, float64:
		default:
			return &DomainError{
				Err:     ErrInvalidValue,
				Message: "value type must be int or float64",
			}
		}
	case FeatureTypeJSON:
	default:
		return &DomainError{
			Err:     ErrInvalidValue,
			Message: fmt.Sprintf("unknown value type: %s", valueType),
		}
	}
	return nil
}
