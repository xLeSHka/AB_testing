package request

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/application/command"
	"backend/internal/application/query"
	"backend/internal/domain/entities"
)

type MetricSpecifiedRequest struct {
	MetricID string `json:"-" param:"metricId" mod:"trim" validate:"required"`
}
type CreateMetricRequest struct {
	SpecifiedRequest
	Name                string  `json:"name" mod:"trim" validate:"required,gte=5,lte=255"`
	NumeratorEvent      string  `json:"numerator_event" mod:"trim" validate:"omitempty,gte=5,lte=255"`
	DenominatorEvent    string  `json:"denominator_event" mod:"trim" validate:"omitempty,gte=5,lte=255"`
	ValueProperty       string  `json:"value_property" mod:"trim" validate:"omitempty,gte=5,lte=255"`
	MetricType          string  `json:"metric_type" mod:"trim" validate:"required"`
	Percentile          float64 `json:"percentile" mod:"trim" validate:"omitempty,gt=0,lte=1"`
	RequiresAttribution *bool   `json:"requires_attribution" validate:"required"`
}

func (req *CreateMetricRequest) ToCreateMetricCommand(ctx context.Context) (*command.CreateMetricCommand, error) {
	metricType, ok := entities.MetricTypeName[entities.MetricType(req.MetricType)]
	if !ok {
		return nil, &entities.DomainError{
			Message: "Metric type not valid",
			Err:     entities.ErrInvalidValue,
		}
	}
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	if metricType == entities.MetricTypeRation {
		if req.DenominatorEvent == "" || req.NumeratorEvent == "" {
			return nil, &entities.DomainError{
				Message: "denominator event or numerator event not set for ratio metric",
				Err:     entities.ErrInvalidValue,
			}
		}
	}
	if metricType == entities.MetricTypePercentile || metricType == entities.MetricAverage {
		if req.ValueProperty == "" {
			return nil, &entities.DomainError{
				Message: "value property not set for percentile/average metric",
				Err:     entities.ErrInvalidValue,
			}
		}
	}
	return &command.CreateMetricCommand{
		Ctx:                 ctx,
		ExperimentID:        id,
		Name:                req.Name,
		NumeratorEvent:      req.NumeratorEvent,
		DenominatorEvent:    req.DenominatorEvent,
		ValueProperty:       req.ValueProperty,
		MetricType:          metricType,
		Percentile:          req.Percentile,
		RequiresAttribution: *req.RequiresAttribution,
	}, nil
}

type GetMetricByIDRequest struct {
	MetricSpecifiedRequest
	SpecifiedRequest
}

func (req *GetMetricByIDRequest) ToGetMetricByIDQuery(ctx context.Context) (*query.GetMetricByID, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	metricID, err := uuid.Parse(req.MetricID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &query.GetMetricByID{
		Ctx:          ctx,
		ExperimentID: id,
		MetricID:     metricID,
	}, nil
}

type UpdateMetricRequest struct {
	SpecifiedRequest
	MetricSpecifiedRequest
	Name                string  `json:"name" mod:"trim" validate:"required,gte=5,lte=255"`
	NumeratorEvent      string  `json:"numerator_event" mod:"trim" validate:"omitempty,gte=5,lte=255"`
	DenominatorEvent    string  `json:"denominator_event" mod:"trim" validate:"omitempty,gte=5,lte=255"`
	ValueProperty       string  `json:"value_property" mod:"trim" validate:"omitempty,gte=5,lte=255"`
	MetricType          string  `json:"metric_type" mod:"trim" validate:"required"`
	Percentile          float64 `json:"percentile" mod:"trim" validate:"omitempty,gt=0,lte=1"`
	RequiresAttribution *bool   `json:"requires_attribution" validate:"required"`
}

func (req *UpdateMetricRequest) ToUpdateMetricCommand(ctx context.Context) (*command.UpdateMetricCommand, error) {
	metricType, ok := entities.MetricTypeName[entities.MetricType(req.MetricType)]
	if !ok {
		return nil, &entities.DomainError{
			Message: "Metric type not valid",
			Err:     entities.ErrInvalidValue,
		}
	}
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid experiment id",
			Err:     entities.ErrInvalidValue,
		}
	}
	metricID, err := uuid.Parse(req.MetricID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid metric id",
			Err:     entities.ErrInvalidValue,
		}
	}
	if metricType == entities.MetricTypeRation {
		if req.DenominatorEvent == "" || req.NumeratorEvent == "" {
			return nil, &entities.DomainError{
				Message: "denominator event or numerator event not set for ratio metric",
				Err:     entities.ErrInvalidValue,
			}
		}
	}
	if metricType == entities.MetricTypePercentile || metricType == entities.MetricAverage {
		if req.ValueProperty == "" {
			return nil, &entities.DomainError{
				Message: "value property not set for percentile/average metric",
				Err:     entities.ErrInvalidValue,
			}
		}
	}
	return &command.UpdateMetricCommand{
		Ctx:                 ctx,
		ID:                  metricID,
		ExperimentID:        id,
		Name:                req.Name,
		NumeratorEvent:      req.NumeratorEvent,
		DenominatorEvent:    req.DenominatorEvent,
		ValueProperty:       req.ValueProperty,
		MetricType:          metricType,
		Percentile:          req.Percentile,
		RequiresAttribution: *req.RequiresAttribution,
	}, nil
}

type DeleteMetricRequest struct {
	MetricSpecifiedRequest
	SpecifiedRequest
}

func (req *DeleteMetricRequest) ToDeleteMetricCommand(ctx context.Context) (*command.DeleteMetricCommand, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	metricID, err := uuid.Parse(req.MetricID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &command.DeleteMetricCommand{
		Ctx:          ctx,
		ExperimentID: id,
		ID:           metricID,
	}, nil
}

type GetListMetricsRequest struct {
	SpecifiedRequest
}

func (req *GetListMetricsRequest) ToGetAllMetricsQuery(ctx context.Context) (*query.GetMetricsByExperimentQuery, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &query.GetMetricsByExperimentQuery{
		Ctx:          ctx,
		ExperimentID: id,
	}, nil
}
