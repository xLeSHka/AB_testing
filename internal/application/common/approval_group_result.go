package common

import (
	"time"

	"github.com/google/uuid"

	"backend/internal/domain/entities"
)

type DecisionResult struct {
	ExperimentID uuid.UUID
	ApproverID   uuid.UUID
	Version      int
	Decision     entities.Status
	Comment      string
	CreatedAt    time.Time
}
type ApprovalGroupResult struct {
	ExperimenterID    uuid.UUID
	ApprovalThreshold int
	Approvers         []uuid.UUID
	CreatedAt         time.Time
	UpdatedAt         time.Time
}
