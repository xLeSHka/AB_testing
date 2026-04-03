package common

import (
	"github.com/google/uuid"

	"backend/internal/domain/entities"
)

type DataQualityResult struct {
	ExperimentID         uuid.UUID
	TimeWindow           entities.TimeWindow
	TotalEvents          int64
	AcceptedEvents       int64
	RejectedEvents       int64
	DuplicateEvents      int64
	PendingAttribution   int64
	AttributionRate      float64
	RejectionReasons     map[string]int64
	TrafficDistribution  map[string]float64
	ExpectedDistribution map[string]float64
	SRMChiSquare         float64
	SRMPValue            *float64
}
