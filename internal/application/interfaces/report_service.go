package interfaces

import (
	"backend/internal/application/query"
)

type ReportService interface {
	GenerateReport(generateRepost *query.GetReportQuery) (*query.GetReportQueryResult, error)
	GenerateInsight(generateInsight *query.GetInsightQuery) (*query.GetInsightQueryResult, error)
}
