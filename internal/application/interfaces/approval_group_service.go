package interfaces

import (
	"backend/internal/application/command"
	"backend/internal/application/query"
)

type ApprovalGroupService interface {
	RemoveApproversFromGroup(removeApproversCommand *command.RemoveApprovesFromGroupCommand) (*command.RemoveApprovesFromGroupCommandResult, error)
	UpdateApprovalGroup(updateApprovalGroupCommand *command.UpdateApprovalGroupCommand) (*command.UpdateApprovalGroupCommandResult, error)
	CreateDecision(createDecisionCommand *command.CreateDecisionCommand) (*command.CreateDecisionCommandResult, error)
	AddApproversToGroup(addApproversCommand *command.AddApproversToGroupCommand) (*command.AddApprovesToGroupCommandResult, error)
	CreateApprovalGroup(createApprovalGroupCommand *command.CreateApprovalGroupCommand) (*command.CreateApprovalGroupCommandResult, error)
	GetAllDecisions(getAllDecisionsQuery *query.GetAllDecisionsQuery) (*query.GetAllDecisionsQueryResult, error)
	GetApproveCount(getApproveCountQuery *query.GetApproveCountQuery) (*query.GetApproveCountQueryResult, error)
	GetApprovalGroup(getApprovalGroupQuery *query.GetApprovalGroupQuery) (*query.GetApprovalGroupQueryResult, error)
}
