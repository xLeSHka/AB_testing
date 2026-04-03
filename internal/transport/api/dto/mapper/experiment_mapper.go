package mapper

import (
	"backend/internal/application/common"
	"backend/internal/transport/api/dto/response"
)

func ToExperimentResponse(experiment *common.ExperimentResult) response.ExperimentResponse {
	vars := make([]response.Variant, 0, len(experiment.Variants))
	for _, v := range experiment.Variants {
		vars = append(vars, response.Variant{
			Name:      v.Name,
			Value:     v.Value,
			IsControl: v.IsControl,
			ID:        v.ID.String(),
			Weight:    float64(v.Weight) / 10000,
		})
	}
	return response.ExperimentResponse{
		ID:          experiment.ID.String(),
		OwnerID:     experiment.OwnerID.String(),
		Name:        experiment.Name,
		Version:     experiment.Version,
		Description: experiment.Description,
		FlagKey:     experiment.FlagKey,
		Status:      string(experiment.Status),
		Salt:        experiment.Salt,
		Layer:       experiment.LayerID,

		Targeting:       experiment.Targeting,
		AudiencePercent: experiment.AudiencePercent,
		CreatedAt:       experiment.CreatedAt,
		Variants:        vars,
		UpdatedAt:       experiment.UpdatedAt,
	}
}

func ToExperimentListResponse(experiment []*common.ExperimentResult, total int64) response.ListExperimentResponse {
	var resp []response.ExperimentResponse
	for _, feature := range experiment {
		resp = append(resp, ToExperimentResponse(feature))
	}
	return response.ListExperimentResponse{
		Experiments: resp,
		Total:       total,
	}
}

func ToExperimentVersionResponse(experiment *common.ExperimentVersionResult) response.ExperimentVersionResponse {
	return response.ExperimentVersionResponse{
		ID:             experiment.ID.String(),
		ExperimentID:   experiment.ExperimentID.String(),
		Version:        experiment.Version,
		Status:         string(experiment.Status),
		ChangedBy:      experiment.ChangedBy.String(),
		ChangedAt:      experiment.ChangedAt,
		ChangeReason:   experiment.ChangeReason,
		ConfigSnapshot: experiment.ConfigSnapshot,
	}
}

func ToExperimentVersionListResponse(expriments []*common.ExperimentVersionResult) response.ListExperimentVersionsRequest {
	var resp []response.ExperimentVersionResponse
	for _, expriment := range expriments {
		resp = append(resp, ToExperimentVersionResponse(expriment))
	}
	return response.ListExperimentVersionsRequest{
		Versions: resp,
	}
}

func ToTargetingFieldResponse(targetFields *common.TargetingFieldResult) []response.TargetingField {
	result := make([]response.TargetingField, 0, len(targetFields.Fields))
	for k, v := range targetFields.Fields {
		result = append(result, response.TargetingField{
			Field:     k,
			ValueType: string(v),
		})
	}
	return result
}

func ToDecisionResponse(decisionResult *common.DecisionResult) response.DecisionResponse {
	return response.DecisionResponse{
		ExperimentID: decisionResult.ExperimentID.String(),
		Version:      decisionResult.Version,
		ApproverID:   decisionResult.ApproverID.String(),
		Decision:     decisionResult.Decision,
		Comment:      decisionResult.Comment,
		CreatedAt:    decisionResult.CreatedAt,
	}
}

func ToRuntimeDecideResponse(decisionResult *common.RuntimeDecideResult) response.RuntimeDecideResponse {
	experimentID := ""
	if decisionResult.ExperimentID != nil {
		experimentID = decisionResult.ExperimentID.String()
	}
	variant := ""
	if decisionResult.Variant != nil {
		variant = *decisionResult.Variant
	}
	return response.RuntimeDecideResponse{
		Value:          decisionResult.Value,
		DecideID:       decisionResult.DecideID,
		ExperimenterID: experimentID,
		Variant:        variant,
	}
}
