package query

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/application/common"
)

type GetLearningByIDQuery struct {
	Ctx context.Context
	ID  uuid.UUID
}
type GetLearningByIDQueryResult struct {
	Result *common.LearningResult
}
type FindSimilarQuery struct {
	Ctx   context.Context
	ID    uuid.UUID
	Limit *int
}
type FindSimilarQueryResult struct {
	Result []*common.LearningResult
}
type GetLearningVersionQuery struct {
	Ctx          context.Context
	Id           uuid.UUID
	ExperimentID uuid.UUID
}
type GetLearningVersionQueryResult struct {
	Result *common.LearningVersionResult
}
type GetLearningVersionsQuery struct {
	Ctx          context.Context
	ExperimentID uuid.UUID
	ChangedBy    uuid.UUID
	Page         *int
	Size         *int
}
type GetLearningVersionsQueryResult struct {
	Result []*common.LearningVersionResult
	Total  int64
}
