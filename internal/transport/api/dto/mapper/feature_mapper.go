package mapper

import (
	"backend/internal/application/common"
	"backend/internal/transport/api/dto/response"
)

func ToFeatureResponse(feature *common.FeatureResult) response.FeatureResponse {
	return response.FeatureResponse{
		ID:           feature.ID.String(),
		Key:          feature.Key,
		Description:  feature.Description,
		ValueType:    string(feature.ValueType),
		DefaultValue: feature.DefaultValue,
		CreatedAt:    feature.CreatedAt,
		UpdatedAt:    feature.UpdatedAt,
	}
}

func ToFeatureListResponse(features []*common.FeatureResult, total int64) response.ListFeatureResponse {
	var resp []response.FeatureResponse
	for _, feature := range features {
		resp = append(resp, ToFeatureResponse(feature))
	}
	return response.ListFeatureResponse{
		Features: resp,
		Total:    total,
	}
}
