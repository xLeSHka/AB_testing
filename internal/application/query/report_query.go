package query

import (
	"context"
	"time"

	"github.com/google/uuid"

	"backend/internal/application/common"
)

type GetReportQuery struct {
	Ctx             context.Context
	ExperimentID    uuid.UUID
	SegmentProperty string
	Start           time.Time
	End             time.Time
	Interval        string
	IntervalValue   int
}
type GetReportQueryResult struct {
	Report          *common.ReportResult
	SegmentedReport *common.SegmentReportResult
}
type GetInsightQuery struct {
	Ctx          context.Context
	ExperimentID uuid.UUID
	Start        time.Time
	End          time.Time
	UserID       uuid.UUID
}
type GetInsightQueryResult struct {
	Result *common.InsightResult
}
