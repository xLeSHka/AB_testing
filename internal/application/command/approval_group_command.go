package command

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/application/common"
	"backend/internal/domain/entities"
)

type CreateApprovalGroupCommand struct {
	Ctx               context.Context
	ExperimenterID    uuid.UUID
	ApprovalThreshold int
	Approvers         []uuid.UUID
}
type CreateApprovalGroupCommandResult struct {
	Result *common.ApprovalGroupResult
}
type CreateDecisionCommand struct {
	Ctx          context.Context
	ExperimentID uuid.UUID
	ApproverID   uuid.UUID
	Role         entities.UserRole
	Decision     entities.Status
	Comment      string
}
type CreateDecisionCommandResult struct {
	Result *common.DecisionResult
}
type RemoveApprovesFromGroupCommand struct {
	Ctx            context.Context
	ExperimenterID uuid.UUID
	Approvers      []uuid.UUID
}
type RemoveApprovesFromGroupCommandResult struct {
	Result *common.ApprovalGroupResult
}
type UpdateApprovalGroupCommand struct {
	Ctx               context.Context
	ExperimenterID    uuid.UUID
	ApprovalThreshold int
}
type UpdateApprovalGroupCommandResult struct {
	Result *common.ApprovalGroupResult
}
type AddApproversToGroupCommand struct {
	Ctx            context.Context
	ExperimenterID uuid.UUID
	Approvers      []uuid.UUID
}
type AddApprovesToGroupCommandResult struct {
	Result *common.ApprovalGroupResult
}
