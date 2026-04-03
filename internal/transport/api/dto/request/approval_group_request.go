package request

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/application/command"
	"backend/internal/application/query"
	"backend/internal/domain/entities"
)

type CreateApprovalGroupRequest struct {
	ExperimenterID    string   `json:"experimenter_id" mod:"trim" validate:"required"`
	ApprovalThreshold int      `json:"approval_threshold" mod:"trim" validate:"required,gte=1"`
	Approvers         []string `json:"approvers" validate:"omitempty,gte=1"`
}

func (r CreateApprovalGroupRequest) ToCreateApprovalGroupCommand(ctx context.Context) (*command.CreateApprovalGroupCommand, error) {
	id, err := uuid.Parse(r.ExperimenterID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	approvers := make([]uuid.UUID, 0, len(r.Approvers))
	for _, a := range r.Approvers {
		approverID, err := uuid.Parse(a)
		if err != nil {
			return nil, &entities.DomainError{
				Message: "invalid user id",
				Err:     entities.ErrInvalidValue,
			}
		}
		approvers = append(approvers, approverID)
	}
	return &command.CreateApprovalGroupCommand{
		Ctx:               ctx,
		ExperimenterID:    id,
		ApprovalThreshold: r.ApprovalThreshold,
		Approvers:         approvers,
	}, nil
}

type RemoveApprovesFromGroupRequest struct {
	SpecifiedRequest
	Approvers []string `json:"approvers" validate:"required,gte=1"`
}

func (r RemoveApprovesFromGroupRequest) ToRemoveApprovesFromGroupCommand(ctx context.Context) (*command.RemoveApprovesFromGroupCommand, error) {
	id, err := uuid.Parse(r.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	approvers := make([]uuid.UUID, 0, len(r.Approvers))
	for _, a := range r.Approvers {
		approverID, err := uuid.Parse(a)
		if err != nil {
			return nil, &entities.DomainError{
				Message: "invalid user id",
				Err:     entities.ErrInvalidValue,
			}
		}
		approvers = append(approvers, approverID)
	}
	return &command.RemoveApprovesFromGroupCommand{
		Ctx:            ctx,
		ExperimenterID: id,
		Approvers:      approvers,
	}, nil
}

type UpdateApprovalGroupRequest struct {
	SpecifiedRequest
	ApprovalThreshold int `json:"approval_threshold" mod:"trim" validate:"required,gte=1"`
}

func (r UpdateApprovalGroupRequest) ToUpdateApprovalGroupCommand(ctx context.Context) (*command.UpdateApprovalGroupCommand, error) {
	id, err := uuid.Parse(r.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}

	return &command.UpdateApprovalGroupCommand{
		Ctx:               ctx,
		ExperimenterID:    id,
		ApprovalThreshold: r.ApprovalThreshold,
	}, nil
}

type AddApproversToGroupRequest struct {
	SpecifiedRequest
	Approvers []string `json:"approvers" validate:"required,gte=1"`
}

func (r AddApproversToGroupRequest) ToAddApproversToGroupCommand(ctx context.Context) (*command.AddApproversToGroupCommand, error) {
	id, err := uuid.Parse(r.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	approvers := make([]uuid.UUID, 0, len(r.Approvers))
	for _, a := range r.Approvers {
		approverID, err := uuid.Parse(a)
		if err != nil {
			return nil, &entities.DomainError{
				Message: "invalid user id",
				Err:     entities.ErrInvalidValue,
			}
		}
		approvers = append(approvers, approverID)
	}
	return &command.AddApproversToGroupCommand{
		Ctx:            ctx,
		ExperimenterID: id,
		Approvers:      approvers,
	}, nil
}

type GetAllDecisionsRequest struct {
	ID             string `json:"-" query:"experimentId" mod:"trim" validate:"omitempty"`
	ApproverID     string `json:"-" query:"approverId" mod:"trim" validate:"omitempty"`
	ExperimenterID string `json:"-" query:"experimenterId" mod:"trim" validate:"omitempty"`
	Version        int    `json:"-" query:"version" mod:"trim" validate:"omitempty,gte=1"`
	Decision       string `json:"-" query:"decision" mod:"trim" validate:"omitempty"`
	PaginationRequest
}

func (req *GetAllDecisionsRequest) ToGetAllDecisionsQuery(ctx context.Context) (*query.GetAllDecisionsQuery, error) {
	var id uuid.UUID
	var err error
	if req.ID == "" {
		id = uuid.Nil
	} else {
		id, err = uuid.Parse(req.ID)
		if err != nil {
			return nil, &entities.DomainError{
				Message: "invalid user id",
				Err:     entities.ErrInvalidValue,
			}
		}
	}
	var experimenterID uuid.UUID
	if req.ExperimenterID == "" {
		experimenterID = uuid.Nil
	} else {
		experimenterID, err = uuid.Parse(req.ExperimenterID)
		if err != nil {
			return nil, &entities.DomainError{
				Message: "invalid user id",
				Err:     entities.ErrInvalidValue,
			}
		}
	}
	var approverID uuid.UUID
	if req.ApproverID == "" {
		approverID = uuid.Nil
	} else {
		approverID, err = uuid.Parse(req.ApproverID)
		if err != nil {
			return nil, &entities.DomainError{
				Message: "invalid user id",
				Err:     entities.ErrInvalidValue,
			}
		}
	}
	if req.Decision != "" {
		if _, ok := entities.Transitions[entities.Status(req.Decision)]; !ok {
			return nil, &entities.DomainError{
				Message: "invalid decision",
				Err:     entities.ErrInvalidValue,
			}
		}
	}
	return &query.GetAllDecisionsQuery{
		Ctx:            ctx,
		ExperimenterID: experimenterID,
		ExperimentID:   id,
		ApproverID:     approverID,
		Version:        req.Version,
		Decision:       entities.Status(req.Decision),
		Page:           req.Page,
		Size:           req.Size,
	}, nil
}

type GetApprovalGroupRequest struct {
	SpecifiedRequest
}

func (req *GetApprovalGroupRequest) ToGetApprovalGroupQuery(ctx context.Context) (*query.GetApprovalGroupQuery, error) {
	experimenterID, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}

	return &query.GetApprovalGroupQuery{
		Ctx:            ctx,
		ExperimenterID: experimenterID,
	}, nil
}
