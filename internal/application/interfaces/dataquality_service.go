package interfaces

import (
	"backend/internal/application/query"
)

type DataQualityService interface {
	GetDataQuality(getQuery *query.GetDataQualityQuery) (*query.GetDataQualityQueryResult, error)
}
