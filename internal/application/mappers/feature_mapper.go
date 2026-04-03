package mappers

import (
	"backend/internal/application/common"
	"backend/internal/domain/entities"
)

func NewFeatureResultFromEntity(entity *entities.Feature) *common.FeatureResult {
	if entity == nil {
		return nil
	}
	return &common.FeatureResult{
		ID:          entity.ID,
		Key:         entity.Key,
		Description: entity.Description,

		ValueType:    entity.ValueType,
		DefaultValue: entity.DefaultValue,
		CreatedAt:    entity.CreatedAt,
		UpdatedAt:    entity.UpdatedAt,
	}
}
