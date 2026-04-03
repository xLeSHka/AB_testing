package query

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/application/common"
)

type GetGuardrailByIDQuery struct {
	Ctx          context.Context
	ID           uuid.UUID
	ExperimentID uuid.UUID
}
type GetGuardrailByIDQueryResult struct {
	Result *common.GuardrailResult
}
type GetAllGuardrailsQuery struct {
	ExperimentID uuid.UUID
	Enabled      *bool
	Ctx          context.Context
}
type GetAllGuardrailsQueryResult struct {
	Result []*common.GuardrailResult
}
type GetGuardrailIncidentsQuery struct {
	Ctx          context.Context
	ID           uuid.UUID
	ExperimentID uuid.UUID
	Page         *int
	Size         *int
}
type GetGuardrailIncidentsQueryResult struct {
	Result []*common.GuardrailIncidentResult
	Total  int64
}
