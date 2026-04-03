package mapper

import (
	"backend/internal/application/common"
	"backend/internal/transport/api/dto/response"
)

func ToLearningResponse(learning *common.LearningResult) response.LearningResponse {
	return response.LearningResponse{
		ExperimentID:   learning.ExperimentID.String(),
		Hypothesis:     learning.Hypothesis,
		MetricID:       learning.MetricID.String(),
		Result:         string(learning.Result),
		Action:         string(learning.Action),
		Outcome:        learning.Outcome,
		Insights:       learning.Insights,
		Reason:         learning.Reason,
		FlagKey:        learning.FlagKey,
		LayerID:        learning.LayerID,
		Target:         learning.Target,
		GuardrailsUsed: learning.GuardrailsUsed,
		MetricTypes:    learning.MetricTypes,
		CreatedBy:      learning.CreatedBy.String(),
		CreatedAt:      learning.CreatedAt,
		UpdatedAt:      learning.CreatedAt,
	}
}

func ToLearningVersionResponse(learningVersion *common.LearningVersionResult) response.LearningVersionResponse {
	return response.LearningVersionResponse{
		ExperimentID: learningVersion.ExperimentID.String(),
		ID:           learningVersion.ID.String(),
		ChangedBy:    learningVersion.ChangedBy.String(),
		ChangeReason: learningVersion.ChangeReason,
		Snapshot:     learningVersion.Snapshot,
	}
}
