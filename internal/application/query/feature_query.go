package query

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/application/common"
)

type GetAllFeatureQuery struct {
	Ctx  context.Context
	Page *int
	Size *int
}

type GetAllFeatureQueryResult struct {
	Result []*common.FeatureResult
	Total  int64
}
type GetFeatureByKeyQuery struct {
	Ctx context.Context
	Key string
}

type GetFeatureByKeyQueryResult struct {
	Result *common.FeatureResult
}
type GetFeatureByIDQuery struct {
	Ctx context.Context
	ID  uuid.UUID
}
type GetFeatureByIDQueryResult struct {
	Result *common.FeatureResult
}
