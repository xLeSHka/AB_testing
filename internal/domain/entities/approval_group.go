package entities

import (
	"time"

	"github.com/google/uuid"
)

type ApprovalGroup struct {
	ExperimenterID    uuid.UUID
	ApprovalThreshold int
	Approvers         []uuid.UUID
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func NewApprovalGroup(experimenterID uuid.UUID, approverIDs []uuid.UUID, approvalThreshold int) (*ApprovalGroup, error) {
	if approvalThreshold < 1 {
		return nil, &DomainError{
			Err:     ErrInvalidValue,
			Message: "threshold must be greater or equal than 1",
		}
	}
	return &ApprovalGroup{
		ExperimenterID:    experimenterID,
		ApprovalThreshold: approvalThreshold,
		Approvers:         approverIDs,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}, nil
}

func (ag *ApprovalGroup) UpdateThreshold(approvalThreshold int) error {
	if approvalThreshold < 1 {
		return &DomainError{
			Err:     ErrInvalidValue,
			Message: "threshold must be greater or equal than 1",
		}
	}
	ag.ApprovalThreshold = approvalThreshold
	ag.UpdatedAt = time.Now()
	return nil
}

func (ag *ApprovalGroup) AddMembers(approvers []uuid.UUID) error {
	ag.Approvers = approvers
	ag.UpdatedAt = time.Now()
	return nil
}

type ExperimentApprove struct {
	ExperimentID   uuid.UUID
	ApproverID     uuid.UUID
	ExperimenterID uuid.UUID
	Version        int
	Decision       Status
	Comment        string
	CreatedAt      time.Time
}

func NewExperimentApprove(experimentID, experimenterID, approverID uuid.UUID, version int, decision, status Status, comment string) (*ExperimentApprove, error) {
	if version < 1 {
		return nil, &DomainError{
			Err:     ErrInvalidValue,
			Message: "version must be greater or equal than 1",
		}
	}
	if !status.IsAllowedTransition(decision) {
		return nil, &DomainError{
			Err:     ErrInvalidValue,
			Message: "decision is not allowed",
		}
	}
	return &ExperimentApprove{
		ExperimentID:   experimentID,
		ExperimenterID: experimenterID,
		ApproverID:     approverID,
		Version:        version,
		Decision:       decision,
		Comment:        comment,
		CreatedAt:      time.Now(),
	}, nil
}
