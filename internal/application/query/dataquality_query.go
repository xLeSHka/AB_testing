package query

import (
	"context"
	"time"

	"github.com/google/uuid"

	"backend/internal/domain/entities"
)

type GetDataQualityQuery struct {
	Ctx          context.Context
	ExperimentID uuid.UUID
	Start        time.Time
	End          time.Time
}
type GetDataQualityQueryResult struct {
	Result *entities.DataQualityMetrics
}
