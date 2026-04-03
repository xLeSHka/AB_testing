package mappers

import (
	"backend/internal/application/common"
	"backend/internal/domain/entities"
)

func NewExperimentResultFromEntity(entity *entities.Experiment) *common.ExperimentResult {
	if entity == nil {
		return nil
	}
	return &common.ExperimentResult{
		ID:              entity.ID,
		OwnerID:         entity.OwnerID,
		FlagKey:         entity.FlagKey,
		Name:            entity.Name,
		Status:          entity.Status,
		Salt:            entity.Salt,
		Version:         entity.Version,
		LayerID:         entity.LayerID,
		Description:     entity.Description,
		Targeting:       entity.TargetingRules,
		AudiencePercent: float64(entity.AudiencePct) / 10000,
		Variants:        entity.Variants,
		CreatedAt:       entity.CreatedAt,
		UpdatedAt:       entity.UpdatedAt,
	}
}

func NewExperimentVersionResultFromEntity(experimentVersion *entities.ExperimentVersion) *common.ExperimentVersionResult {
	if experimentVersion == nil {
		return nil
	}
	return &common.ExperimentVersionResult{
		ID:             experimentVersion.ID,
		ExperimentID:   experimentVersion.ExperimentID,
		Version:        experimentVersion.Version,
		Status:         experimentVersion.Status,
		ChangedBy:      experimentVersion.ChangedBy,
		ChangedAt:      experimentVersion.ChangedAt,
		ConfigSnapshot: experimentVersion.ConfigSnapshot,
		ChangeReason:   experimentVersion.ChangeReason,
	}
}

func NewTargetingFieldsResultFromEntity(targetingFields *entities.TargetingField) *common.TargetingFieldResult {
	if targetingFields == nil {
		return nil
	}
	res := &common.TargetingFieldResult{Fields: make(map[string]entities.FieldType)}
	for k, v := range targetingFields.Fields {
		res.Fields[k] = v
	}
	return res
}
