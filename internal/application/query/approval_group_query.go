package query

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/application/common"
	"backend/internal/domain/entities"
)

type GetAllDecisionsQuery struct {
	Ctx            context.Context
	ExperimentID   uuid.UUID
	ApproverID     uuid.UUID
	ExperimenterID uuid.UUID
	Version        int
	Decision       entities.Status
	Page           *int
	Size           *int
}
type GetAllDecisionsQueryResult struct {
	Result []*common.DecisionResult
}
type GetApprovalGroupQuery struct {
	Ctx            context.Context
	ExperimenterID uuid.UUID
}
type GetApprovalGroupQueryResult struct {
	Result *common.ApprovalGroupResult
}
type GetApproveCountQuery struct {
	Ctx          context.Context
	ExperimentID uuid.UUID
	Version      int
	Decision     entities.Status
}
type GetApproveCountQueryResult struct {
	Result int64
}
