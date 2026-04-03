package repositories

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/domain/entities"
)

type ApprovalGroupRepository interface {
	RemoveApproversFromGroup(ctx context.Context, experimenterID uuid.UUID, approverIDs []uuid.UUID) error
	UpdateApprovalGroup(ctx context.Context, approvalGroup *entities.ApprovalGroup) error
	CreateDecision(ctx context.Context, experimentApproval *entities.ExperimentApprove, experiment, experimentSnapshot *entities.Experiment) error
	AddApproversToGroup(ctx context.Context, experimenterID uuid.UUID, approverIDs []uuid.UUID) error
	CreateApprovalGroup(ctx context.Context, approvalGroup *entities.ApprovalGroup) error
	GetAllDecisions(ctx context.Context, experimentID, approverID, experimenterID uuid.UUID, version int, decision entities.Status, filter entities.PaginationFilter) ([]entities.ExperimentApprove, error)
	GetApproveCount(ctx context.Context, experimenterID uuid.UUID, version int, decision entities.Status) (int64, error)
	GetApprovalGroup(ctx context.Context, experimentID uuid.UUID) (*entities.ApprovalGroup, error)
}
