package request

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/application/command"
	"backend/internal/application/query"
	"backend/internal/domain/entities"
)

type CreateLearningRequest struct {
	SpecifiedRequest
	Hypothesis string `json:"hypothesis" validate:"required,gte=1,lte=255"`
	MetricID   string `json:"metric_id" validate:"required"`
	Reason     string `json:"reason" validate:"required,gte=1,lte=255"`
	Result     string `json:"result" validate:"required,gte=1,lte=255"`
	Action     string `json:"action" validate:"required"`
	Outcome    string `json:"outcome" validate:"required,gte=1,lte=255"`
	Insights   string `json:"insights" validate:"required,gte=1,lte=255"`
}

func (req *CreateLearningRequest) ToCreateLearningCommand(userID uuid.UUID, ctx context.Context) (*command.CreateLearningCommand, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "Invalid experiment ID",
			Err:     entities.ErrInvalidValue,
		}
	}
	metricID, err := uuid.Parse(req.MetricID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "Invalid metric ID",
			Err:     entities.ErrInvalidValue,
		}
	}
	result, ok := entities.LearningResults[entities.LearningResult(req.Result)]
	if !ok {
		return nil, &entities.DomainError{
			Message: "Invalid result",
			Err:     entities.ErrInvalidValue,
		}
	}
	action, ok := entities.LearningActions[entities.LearningAction(req.Action)]
	if !ok {
		return nil, &entities.DomainError{
			Message: "Invalid action",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &command.CreateLearningCommand{
		Ctx:          ctx,
		ExperimentID: id,
		Reason:       req.Reason,
		MetricID:     metricID,
		Result:       result,
		Action:       action,
		Outcome:      req.Outcome,
		Insights:     req.Insights,
		CreatedBy:    userID,
	}, nil
}

type GetSimilarRequest struct {
	SpecifiedRequest
	Limit *int `json:"-" query:"limit" mod:"trim" validate:"omitempty,gte=1,lte=15"`
}

func (req *GetSimilarRequest) ToFindSimilarQuery(ctx context.Context) (*query.FindSimilarQuery, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "Invalid experiment ID",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &query.FindSimilarQuery{
		Ctx:   ctx,
		ID:    id,
		Limit: req.Limit,
	}, nil
}

type GetLearningRequest struct {
	SpecifiedRequest
}

func (req *GetLearningRequest) ToGetLearningByIDQuery(ctx context.Context) (*query.GetLearningByIDQuery, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "Invalid experiment ID",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &query.GetLearningByIDQuery{
		Ctx: ctx,
		ID:  id,
	}, nil
}

type VersionSpecifiedRequest struct {
	VerID string `json:"-" param:"verId" validate:"required"`
}
type GetLearningVersionRequest struct {
	SpecifiedRequest
	VersionSpecifiedRequest
}

func (req *GetLearningVersionRequest) ToGetLearningVersionByID(ctx context.Context) (*query.GetLearningVersionQuery, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "Invalid experiment ID",
			Err:     entities.ErrInvalidValue,
		}
	}
	verID, err := uuid.Parse(req.VerID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "Invalid experiment ID",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &query.GetLearningVersionQuery{
		Ctx:          ctx,
		Id:           verID,
		ExperimentID: id,
	}, nil
}

type GetAllVersionsByExperimentIDRequest struct {
	SpecifiedRequest
	ChangedBy string `json:"-" query:"changedBy" validate:"omitempty"`
	Page      *int   `json:"-" query:"page" validate:"omitempty,gte=0,lte=100"`
	Size      *int   `json:"-" query:"size" validate:"omitempty,gte=1,lte=100"`
}

func (req *GetAllVersionsByExperimentIDRequest) ToGetAllLearningVersionByExperimentID(ctx context.Context) (*query.GetLearningVersionsQuery, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "Invalid experiment ID",
			Err:     entities.ErrInvalidValue,
		}
	}
	var changedBy uuid.UUID
	if req.ChangedBy != "" {
		changedBy, err = uuid.Parse(req.ChangedBy)
		if err != nil {
			return nil, &entities.DomainError{
				Message: "Invalid experiment ID",
				Err:     entities.ErrInvalidValue,
			}
		}
	}
	return &query.GetLearningVersionsQuery{
		Ctx:          ctx,
		ChangedBy:    changedBy,
		ExperimentID: id,
		Page:         req.Page,
		Size:         req.Size,
	}, nil
}

type UpdateLearningRequest struct {
	SpecifiedRequest
	Hypothesis string `json:"hypothesis" validate:"required,gte=1,lte=255"`
	MetricID   string `json:"metric_id" validate:"required"`
	Reason     string `json:"reason" validate:"required,gte=1,lte=255"`
	Result     string `json:"result" validate:"required,gte=1,lte=255"`
	Action     string `json:"action" validate:"required"`
	Outcome    string `json:"outcome" validate:"required,gte=1,lte=255"`
	Insights   string `json:"insights" validate:"required,gte=1,lte=255"`
}

func (req *UpdateLearningRequest) ToUpdateLearningCommand(userID uuid.UUID, ctx context.Context) (*command.UpdateLearningCommand, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "Invalid experiment ID",
			Err:     entities.ErrInvalidValue,
		}
	}
	metricID, err := uuid.Parse(req.MetricID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "Invalid metric ID",
			Err:     entities.ErrInvalidValue,
		}
	}
	result, ok := entities.LearningResults[entities.LearningResult(req.Result)]
	if !ok {
		return nil, &entities.DomainError{
			Message: "Invalid result",
			Err:     entities.ErrInvalidValue,
		}
	}
	action, ok := entities.LearningActions[entities.LearningAction(req.Action)]
	if !ok {
		return nil, &entities.DomainError{
			Message: "Invalid action",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &command.UpdateLearningCommand{
		Ctx:          ctx,
		ExperimentID: id,
		MetricID:     metricID,
		Result:       result,
		Reason:       req.Reason,
		Action:       action,
		Outcome:      req.Outcome,
		Insights:     req.Insights,
		CreatedBy:    userID,
	}, nil
}
