package request

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/application/command"
	"backend/internal/application/query"
	"backend/internal/domain/entities"
)

type CreateFeatureRequest struct {
	Key          string      `json:"key" mod:"trim" validate:"required,lte=256"`
	Description  string      `json:"description" mod:"trim" validate:"omitempty,lte=500"`
	ValueType    string      `json:"value_type" mod:"trim" validate:"required,gte=1"`
	DefaultValue interface{} `json:"default_value" mod:"trim" validate:"required"`
}

func (req *CreateFeatureRequest) ToCreateFeatureCommand(ctx context.Context) (*command.CreateFeatureCommand, error) {
	return &command.CreateFeatureCommand{
		Ctx:          ctx,
		Key:          req.Key,
		Description:  req.Description,
		Type:         entities.ValueType(req.ValueType),
		DefaultValue: req.DefaultValue,
	}, nil
}

type UpdateFeatureRequest struct {
	SpecifiedRequest
	DefaultValue interface{} `json:"default_value" mod:"trim" validate:"required"`
}

func (req *UpdateFeatureRequest) ToUpdateFeatureDefaultValueCommand(ctx context.Context) (*command.UpdateFeatureDefaultValueCommand, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &command.UpdateFeatureDefaultValueCommand{
		Ctx:          ctx,
		ID:           id,
		DefaultValue: req.DefaultValue,
	}, nil
}

type GetAllFeatures struct {
	PaginationRequest
}

func (req *GetAllFeatures) ToGetAllFeatureQuery(ctx context.Context) (*query.GetAllFeatureQuery, error) {
	return &query.GetAllFeatureQuery{
		Ctx:  ctx,
		Page: req.Page,
		Size: req.Size,
	}, nil
}

type GetFeatureRequest struct {
	SpecifiedRequest
}

func (req *GetFeatureRequest) ToGetFeatureByIDQuery(ctx context.Context) (*query.GetFeatureByIDQuery, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &query.GetFeatureByIDQuery{
		Ctx: ctx,
		ID:  id,
	}, nil
}
