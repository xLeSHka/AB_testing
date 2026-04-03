package common

import (
	"time"

	"github.com/google/uuid"

	"backend/internal/domain/entities"
)

type MetricResult struct {
	ID                  uuid.UUID
	Name                string
	NumeratorEvent      string
	DenominatorEvent    string
	ValueProperty       string
	MetricType          entities.MetricType
	Percentile          float64
	RequiresAttribution bool
	ExperimentID        uuid.UUID
	CreatedAt           time.Time
	UpdatedAt           time.Time
}
