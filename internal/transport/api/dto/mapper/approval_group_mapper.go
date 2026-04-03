package mapper

import (
	"backend/internal/application/common"
	"backend/internal/transport/api/dto/response"
)

func ToApprovalGroupResponse(approvalGroup *common.ApprovalGroupResult) response.ApprovalGroupResponse {
	var res []string
	if approvalGroup.Approvers != nil {
		res = make([]string, 0, len(approvalGroup.Approvers))
		for _, approver := range approvalGroup.Approvers {
			res = append(res, approver.String())
		}
	}
	return response.ApprovalGroupResponse{
		ExperimenterID:    approvalGroup.ExperimenterID.String(),
		ApprovalThreshold: approvalGroup.ApprovalThreshold,
		Approvers:         res,
		CreatedAt:         approvalGroup.CreatedAt,
		UpdatedAt:         approvalGroup.UpdatedAt,
	}
}
