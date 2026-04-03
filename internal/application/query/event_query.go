package query

import (
	"context"

	"backend/internal/application/common"
)

type GetEventTypeByKeyQuery struct {
	Ctx context.Context
	Key string
}
type GetEventTypeByKeyQueryResult struct {
	Result *common.EventTypeResult
}
type GetListEventTypeQuery struct {
	Ctx        context.Context
	IsArchived *bool
}
type GetListEventTypeQueryResult struct {
	Result []*common.EventTypeResult
}
