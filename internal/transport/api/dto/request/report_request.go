package request

import (
	"context"
	"time"

	"github.com/google/uuid"

	"backend/internal/application/query"
	"backend/internal/domain/entities"
)

type GetReportRequest struct {
	SpecifiedRequest
	Start         string `json:"-" query:"start" mod:"trim" validate:"required"`
	End           string `json:"-" query:"end" mod:"trim" validate:"required"`
	IntervalValue int    `json:"-" query:"interval_value" mod:"trim" validate:"omitempty,gt=0"`
	Interval      string `json:"-" query:"interval" validate:"omitempty"`
}

func (req *GetReportRequest) ToGenerateReportCommand(ctx context.Context) (*query.GetReportQuery, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	start, err := time.Parse(time.RFC3339, req.Start)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid start time",
			Err:     entities.ErrInvalidValue,
		}
	}
	end, err := time.Parse(time.RFC3339, req.End)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid end time",
			Err:     entities.ErrInvalidValue,
		}
	}
	if req.Interval == "" {
		if req.IntervalValue != 0 {
			return nil, &entities.DomainError{
				Message: "interval cannot be empty with interval value",
				Err:     entities.ErrInvalidValue,
			}
		}
	}
	if req.IntervalValue == 0 {
		if req.Interval != "" {
			return nil, &entities.DomainError{
				Message: "interval value cannot be 0 with interval",
				Err:     entities.ErrInvalidValue,
			}
		}
	}
	if req.Interval == "" {
		req.Interval = "HOUR"
		req.IntervalValue = 1
	}
	switch req.Interval {
	case "HOUR", "DAY", "WEEK", "MONTH", "YEAR":
	default:
		return nil, &entities.DomainError{
			Message: "invalid interval value",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &query.GetReportQuery{
		Ctx:           ctx,
		ExperimentID:  id,
		Start:         start.UTC(),
		End:           end.UTC(),
		Interval:      req.Interval,
		IntervalValue: req.IntervalValue,
	}, nil
}

type GetSegmentedReport struct {
	SpecifiedRequest
	Start   string `json:"-" query:"start" mod:"trim" validate:"required"`
	End     string `json:"-" query:"end" mod:"trim" validate:"required"`
	Segment string `json:"-" query:"segment" mod:"trim" validate:"required"`
}

func (req *GetSegmentedReport) ToGenerateSegmentedReportCommand(ctx context.Context) (*query.GetReportQuery, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	start, err := time.Parse(time.RFC3339, req.Start)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid start time",
			Err:     entities.ErrInvalidValue,
		}
	}
	end, err := time.Parse(time.RFC3339, req.End)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid end time",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &query.GetReportQuery{
		Ctx:             ctx,
		ExperimentID:    id,
		Start:           start.UTC(),
		End:             end.UTC(),
		SegmentProperty: req.Segment,
	}, nil
}

type GetInsightRequest struct {
	SpecifiedRequest
	Start string `json:"-" query:"start" mod:"trim" validate:"required"`
	End   string `json:"-" query:"end" mod:"trim" validate:"required"`
}

func (req *GetInsightRequest) ToGenerateInsightCommand(userID uuid.UUID, ctx context.Context) (*query.GetInsightQuery, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	start, err := time.Parse(time.RFC3339, req.Start)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid start time",
			Err:     entities.ErrInvalidValue,
		}
	}
	end, err := time.Parse(time.RFC3339, req.End)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid end time",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &query.GetInsightQuery{
		Ctx:          ctx,
		ExperimentID: id,
		Start:        start.UTC(),
		End:          end.UTC(),
		UserID:       userID,
	}, nil
}
