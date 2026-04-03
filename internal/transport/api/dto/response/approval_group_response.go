package response

import (
	"time"
)

type ApprovalGroupResponse struct {
	ExperimenterID    string    `json:"experimenter_id"`
	ApprovalThreshold int       `json:"approval_threshold"`
	Approvers         []string  `json:"approvers"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type GetAllDecisionsResponse struct {
	Decisions []DecisionResponse `json:"decisions"`
}
