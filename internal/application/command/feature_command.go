package command

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/application/common"
	"backend/internal/domain/entities"
)

type CreateFeatureCommand struct {
	Ctx          context.Context
	Key          string
	Description  string
	Type         entities.ValueType
	DefaultValue interface{}
}
type CreateFeatureCommandResult struct {
	Result *common.FeatureResult
}
type UpdateFeatureDefaultValueCommand struct {
	Ctx          context.Context
	ID           uuid.UUID
	DefaultValue interface{}
}
type UpdateFeatureDefaultValueCommandResult struct {
	Result *common.FeatureResult
}
