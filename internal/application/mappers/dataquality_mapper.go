package mappers

import (
	"backend/internal/application/common"
	"backend/internal/domain/entities"
)

func NewDataQualityFromEntity(entity *entities.DataQualityMetrics) *common.DataQualityResult {
	return &common.DataQualityResult{
		ExperimentID:         entity.ExperimentID,
		TimeWindow:           entity.TimeWindow,
		TotalEvents:          entity.TotalEvents,
		AcceptedEvents:       entity.AcceptedEvents,
		RejectedEvents:       entity.RejectedEvents,
		DuplicateEvents:      entity.DuplicateEvents,
		PendingAttribution:   entity.PendingAttribution,
		AttributionRate:      entity.AttributionRate,
		RejectionReasons:     entity.RejectionReasons,
		TrafficDistribution:  entity.TrafficDistribution,
		ExpectedDistribution: entity.ExpectedDistribution,
		SRMChiSquare:         entity.SRMChiSquare,
		SRMPValue:            entity.SRMPValue,
	}
}
