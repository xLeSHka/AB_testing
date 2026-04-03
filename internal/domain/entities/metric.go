package entities

import (
	"time"

	"github.com/google/uuid"
)

type MetricType string

const (
	MetricTypeCount      MetricType = "count"
	MetricTypeRation     MetricType = "ratio"
	MetricAverage        MetricType = "average"
	MetricTypePercentile MetricType = "percentile"
)

var MetricTypeName = map[MetricType]MetricType{
	MetricTypeCount:      MetricTypeCount,
	MetricTypeRation:     MetricTypeRation,
	MetricAverage:        MetricAverage,
	MetricTypePercentile: MetricTypePercentile,
}

type Metric struct {
	ID                  uuid.UUID
	Name                string
	Type                MetricType
	NumeratorEvent      string
	DenominatorEvent    string
	ValueProperty       string
	Percentile          float64
	RequiresAttribution bool
	ExperimentID        uuid.UUID
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

func NewMetric(name, numeratorEvent, denominatorEvent, valueProperty string, metricType MetricType, percentile float64, requiresAttribution bool, experimentID uuid.UUID) (*Metric, error) {
	if _, ok := MetricTypeName[metricType]; !ok {
		return nil, &DomainError{
			Message: "Invalid Metric Type",
			Err:     ErrInvalidValue,
		}
	}
	if metricType == MetricAverage || metricType == MetricTypePercentile {
		if valueProperty == "" {
			return nil, &DomainError{
				Message: "Value property is required for average metric",
				Err:     ErrInvalidValue,
			}
		}
	}
	return &Metric{
		ID:                  uuid.New(),
		Name:                name,
		Type:                metricType,
		NumeratorEvent:      numeratorEvent,
		DenominatorEvent:    denominatorEvent,
		ValueProperty:       valueProperty,
		Percentile:          percentile,
		RequiresAttribution: requiresAttribution,
		ExperimentID:        experimentID,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}, nil
}

func (m *Metric) Update(name, numeratorEvent, denominatorEvent, valueProperty string, metricType MetricType, percentile float64, requiresAttribution bool) error {
	if _, ok := MetricTypeName[metricType]; !ok {
		return &DomainError{
			Message: "Invalid Metric Type",
			Err:     ErrInvalidValue,
		}
	}
	m.Name = name
	m.Type = metricType
	m.NumeratorEvent = numeratorEvent
	m.DenominatorEvent = denominatorEvent
	m.ValueProperty = valueProperty
	m.Percentile = percentile
	m.RequiresAttribution = requiresAttribution
	m.UpdatedAt = time.Now()
	return nil
}
