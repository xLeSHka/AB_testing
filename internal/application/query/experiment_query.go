package query

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/application/common"
)

type GetExperimentByIDQuery struct {
	Ctx context.Context
	ID  uuid.UUID
}
type GetExperimentByIDQueryResult struct {
	Result *common.ExperimentResult
}
type GetAllExperimentsQuery struct {
	Ctx    context.Context
	Page   *int
	Size   *int
	Status string
}
type GetRuntimeDecideQuery struct {
	Ctx            context.Context
	SubjectID      string
	TargetingField map[string]interface{}
	Flags          []string
}
type GetRuntimeDecideResult struct {
	Results []*common.RuntimeDecideResult
}
type GetAllExperimentsQueryResult struct {
	Result []*common.ExperimentResult
	Total  int64
}
type GetAllExperimentVersionsQuery struct {
	Ctx          context.Context
	ExperimentID uuid.UUID
	ChangedBy    uuid.UUID
}
type GetAllExperimentVersionsQueryResult struct {
	Results []*common.ExperimentVersionResult
}
type GetExperimentVersionByIdQuery struct {
	Ctx          context.Context
	ID           uuid.UUID
	ExperimentID uuid.UUID
}
type GetExperimentVersionByIdQueryResult struct {
	Result *common.ExperimentVersionResult
}
type GetTargetingFieldsQueryResult struct {
	Results *common.TargetingFieldResult
}
