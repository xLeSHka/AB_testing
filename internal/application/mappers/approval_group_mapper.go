package mappers

import (
	"backend/internal/application/common"
	"backend/internal/domain/entities"
)

func NewApprovalGroupResultFromEntity(entity *entities.ApprovalGroup) *common.ApprovalGroupResult {
	if entity == nil {
		return nil
	}
	return &common.ApprovalGroupResult{
		ExperimenterID:    entity.ExperimenterID,
		ApprovalThreshold: entity.ApprovalThreshold,
		Approvers:         entity.Approvers,
		CreatedAt:         entity.CreatedAt,
		UpdatedAt:         entity.UpdatedAt,
	}
}

func NewDecisionResultFromEntity(entity *entities.ExperimentApprove) *common.DecisionResult {
	if entity == nil {
		return nil
	}
	return &common.DecisionResult{
		ExperimentID: entity.ExperimentID,
		ApproverID:   entity.ApproverID,
		Version:      entity.Version,
		Decision:     entity.Decision,
		CreatedAt:    entity.CreatedAt,
		Comment:      entity.Comment,
	}
}
