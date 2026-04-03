package request

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/application/command"
	"backend/internal/application/query"
	"backend/internal/domain/entities"
)

type CreateExperimentRequest struct {
	FlagKey           string    `json:"flag_key" mod:"trim" validate:"required,lte=256"`
	Description       string    `json:"description" mod:"trim" validate:"omitempty,lte=500"`
	Layer             string    `json:"layer" mod:"trim" validate:"omitempty,required_with=LayerAllocPercent,lte=256"`
	LayerAllocPercent float64   `json:"layer_alloc_percent" mod:"trim" validate:"omitempty,required_with=Layer,gt=0,lte=1"`
	Name              string    `json:"name" mod:"trim" validate:"required,lte=256"`
	Salt              string    `json:"salt" mod:"trim" validate:"omitempty,lte=256"`
	Targeting         string    `json:"targeting" mod:"trim" validate:"omitempty,lte=1000"`
	AudiencePercent   float64   `json:"audience_percent" mod:"trim" validate:"required,gt=0,lte=1"`
	Variants          []Variant `json:"variants" validate:"required,gte=1"`
}
type Variant struct {
	Name      string      `json:"name" mod:"trim" validate:"required,lte=256"`
	Value     interface{} `json:"value" mod:"trim" validate:"required"`
	Weight    float64     `json:"weight" mod:"trim" validate:"required,gt=0"`
	IsControl *bool       `json:"is_control" mod:"trim" validate:"required"`
}

func (req *CreateExperimentRequest) ToCreateExperimentCommand(ownerID uuid.UUID, ctx context.Context) (*command.CreateExperimentCommand, error) {
	vars := make([]*entities.Variant, 0, len(req.Variants))
	for _, v := range req.Variants {
		vars = append(vars, &entities.Variant{
			Name:      v.Name,
			Value:     v.Value,
			Weight:    int(v.Weight * 10000),
			IsControl: *v.IsControl,
		})
	}
	if req.Layer != "" && req.LayerAllocPercent == 0 || req.LayerAllocPercent > 0 && req.Layer == "" {
		return nil, &entities.DomainError{
			Message: "must layer and layer alloc percent together",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &command.CreateExperimentCommand{
		Ctx:               ctx,
		Description:       req.Description,
		Name:              req.Name,
		Targeting:         req.Targeting,
		LayerID:           req.Layer,
		LayerAllocPercent: int(req.LayerAllocPercent * 10000),
		AudiencePercent:   int(req.AudiencePercent * 10000),
		OwnerID:           ownerID,
		FlagKey:           req.FlagKey,
		Salt:              req.Salt,
		Variants:          vars,
	}, nil
}

type UpdateExperimentRequest struct {
	SpecifiedRequest
	Description       string    `json:"description" mod:"trim" validate:"omitempty,lte=500"`
	Name              string    `json:"name" mod:"trim" validate:"omitempty,lte=256"`
	Layer             *string   `json:"layer" mod:"trim" validate:"omitempty,required_with=LayerAllocPercent,lte=256"`
	LayerAllocPercent *float64  `json:"layer_alloc_percent" mod:"trim" validate:"omitempty,required_with=Layer,gt=0,lte=1"`
	Targeting         *string   `json:"targeting" mod:"trim" validate:"omitempty,lte=1000"`
	AudiencePercent   *float64  `json:"audience_percent" mod:"trim" validate:"omitempty,gt=0,lte=1"`
	Variants          []Variant `json:"variants" validate:"omitempty,gte=1"`
}

func (req *UpdateExperimentRequest) ToUpdateExperimentCommand(changedBy uuid.UUID, ctx context.Context) (*command.UpdateExperimentCommand, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	vars := make([]*entities.Variant, 0, len(req.Variants))
	for _, v := range req.Variants {
		vars = append(vars, &entities.Variant{
			Name:      v.Name,
			Value:     v.Value,
			Weight:    int(v.Weight * 10000),
			IsControl: *v.IsControl,
		})
	}
	var audiencePercent *int
	if req.AudiencePercent != nil {
		audiencePct := int(*req.AudiencePercent * 10000)
		audiencePercent = &audiencePct
	}
	if req.Layer != nil && req.LayerAllocPercent == nil || req.LayerAllocPercent != nil && req.Layer == nil {
		return nil, &entities.DomainError{
			Message: "must layer and layer alloc percent together",
			Err:     entities.ErrInvalidValue,
		}
	}
	var layerAllocPercent *int
	if req.LayerAllocPercent != nil {
		layerAllocPct := int(*req.LayerAllocPercent * 10000)
		layerAllocPercent = &layerAllocPct
	}
	return &command.UpdateExperimentCommand{
		Ctx:               ctx,
		ID:                id,
		ChangedBy:         changedBy,
		Description:       req.Description,
		Name:              req.Name,
		Targeting:         req.Targeting,
		LayerID:           req.Layer,
		LayerAllocPercent: layerAllocPercent,
		AudiencePercent:   audiencePercent,
		Variants:          vars,
	}, nil
}

type UpdateExperimentStatusRequest struct {
	SpecifiedRequest
	Status string `json:"status" mod:"trim" validate:"required"`
}

func (req *UpdateExperimentStatusRequest) ToUpdateExperimentStatusCommand(changedBy uuid.UUID, ctx context.Context) (*command.UpdateExperimentStatusCommand, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	if _, ok := entities.Transitions[entities.Status(req.Status)]; !ok {
		return nil, &entities.DomainError{
			Message: "invalid experiment status",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &command.UpdateExperimentStatusCommand{
		Ctx:       ctx,
		ID:        id,
		ChangedBy: changedBy,
		Status:    entities.Status(req.Status),
	}, nil
}

type UpdateExperimentSaltRequest struct {
	SpecifiedRequest
	Salt string `json:"salt" mod:"trim" validate:"required,lte=256"`
}

func (req *UpdateExperimentSaltRequest) ToUpdateExperimentSaltCommand(changedBy uuid.UUID, ctx context.Context) (*command.UpdateExperimentSaltCommand, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &command.UpdateExperimentSaltCommand{
		Ctx:       ctx,
		ID:        id,
		ChangedBy: changedBy,
		Salt:      req.Salt,
	}, nil
}

type GetAllExperiments struct {
	PaginationRequest
	Status string `json:"-" query:"status" validate:"omitempty"`
}

func (req *GetAllExperiments) ToGetAllExperimentQuery(ctx context.Context) (*query.GetAllExperimentsQuery, error) {
	return &query.GetAllExperimentsQuery{
		Ctx:    ctx,
		Page:   req.Page,
		Size:   req.Size,
		Status: req.Status,
	}, nil
}

type GetExperimentRequest struct {
	SpecifiedRequest
}

func (req *GetExperimentRequest) ToGetExperimentByIDQuery(ctx context.Context) (*query.GetExperimentByIDQuery, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &query.GetExperimentByIDQuery{
		Ctx: ctx,
		ID:  id,
	}, nil
}

type TargetingField struct {
	Field     string `json:"field"`
	ValueType string `json:"value_type"`
}

type AddTargetingFieldsRequest struct {
	Fields []TargetingField `json:"fields" mod:"trim" validate:"required,gte=1"`
}

func (req *AddTargetingFieldsRequest) ToAddTargetingFieldCommand(ctx context.Context) (*command.AddTargetingFieldCommand, error) {
	targetingField := &entities.TargetingField{Fields: make(map[string]entities.FieldType)}
	for _, field := range req.Fields {
		fieldType, ok := entities.TargetingFields[entities.FieldType(field.ValueType)]
		if !ok {
			return nil, &entities.DomainError{
				Message: "invalid field type",
				Err:     entities.ErrInvalidValue,
			}
		}
		targetingField.Fields[field.Field] = fieldType
	}
	return &command.AddTargetingFieldCommand{
		Ctx:            ctx,
		TargetingField: targetingField,
	}, nil
}

type RemoveTargetingFieldsRequest struct {
	Fields []string `json:"fields" mod:"trim" validate:"required,gte=1"`
}

func (req *RemoveTargetingFieldsRequest) ToRemoveTargetingFields(ctx context.Context) (*command.RemoveTargetingFieldCommand, error) {
	return &command.RemoveTargetingFieldCommand{
		Ctx:            ctx,
		TargetingField: req.Fields,
	}, nil
}

type GetAllExperimentVersionsRequest struct {
	SpecifiedRequest
	ChangedBy string `json:"-" query:"changedBy" mod:"trim" validate:"omitempty"`
}

func (req *GetAllExperimentVersionsRequest) ToGetAllExperimentVersionsQuery(ctx context.Context) (*query.GetAllExperimentVersionsQuery, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	var changedBy uuid.UUID
	if req.ChangedBy != "" {
		changedBy, err = uuid.Parse(req.ChangedBy)
		if err != nil {
			return nil, &entities.DomainError{
				Message: "invalid user id",
				Err:     entities.ErrInvalidValue,
			}
		}
	} else {
		changedBy = uuid.Nil
	}
	return &query.GetAllExperimentVersionsQuery{
		Ctx:          ctx,
		ChangedBy:    changedBy,
		ExperimentID: id,
	}, nil
}

type GetExperimentVersionsRequest struct {
	SpecifiedRequest
	VerID string `json:"-" param:"verId" mod:"trim" validate:"required"`
}

func (req *GetExperimentVersionsRequest) ToGetExperimentVersionByIDQuery(ctx context.Context) (*query.GetExperimentVersionByIdQuery, error) {
	id, err := uuid.Parse(req.VerID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	experimentID, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &query.GetExperimentVersionByIdQuery{
		Ctx:          ctx,
		ID:           id,
		ExperimentID: experimentID,
	}, nil
}

type CreateDecisionRequest struct {
	SpecifiedRequest
	Decision string `json:"decision" mod:"trim" validate:"required"`
	Comment  string `json:"comment" mod:"trim" validate:"required,gte=5"`
}

func (r CreateDecisionRequest) ToCreateDecisionCommand(approverID uuid.UUID, role entities.UserRole, ctx context.Context) (*command.CreateDecisionCommand, error) {
	id, err := uuid.Parse(r.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	err = entities.ValidateRole(role)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid role",
			Err:     entities.ErrInvalidValue,
		}
	}
	if _, ok := entities.Transitions[entities.Status(r.Decision)]; !ok {
		return nil, &entities.DomainError{
			Message: "invalid decision",
			Err:     entities.ErrInvalidValue,
		}
	}
	if entities.Status(r.Decision) != entities.StatusApproved && entities.Status(r.Decision) != entities.StatusRejected && entities.Status(r.Decision) != entities.StatusDraft {
		return nil, &entities.DomainError{
			Message: "invalid decision",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &command.CreateDecisionCommand{
		Ctx:          ctx,
		ExperimentID: id,
		ApproverID:   approverID,
		Role:         role,
		Decision:     entities.Status(r.Decision),
		Comment:      r.Comment,
	}, nil
}

type UserAttributes struct {
	Field string      `json:"field" mod:"trim" validate:"required"`
	Value interface{} `json:"value" mod:"trim" validate:"required"`
}
type GetRuntimeDecideRequest struct {
	SubjectID      string           `json:"subject_id" validate:"required,gte=1"`
	UserAttributes []UserAttributes `json:"fields" mod:"trim" validate:"omitempty"`
	Flags          []string         `json:"flags" mod:"trim" validate:"required,gte=1"`
}

func (r *GetRuntimeDecideRequest) ToGetRuntimeDecideQuery(ctx context.Context) (*query.GetRuntimeDecideQuery, error) {
	targetingFields := make(map[string]interface{})
	for _, field := range r.UserAttributes {
		targetingFields[field.Field] = field.Value
	}
	return &query.GetRuntimeDecideQuery{
		Ctx:            ctx,
		SubjectID:      r.SubjectID,
		TargetingField: targetingFields,
		Flags:          r.Flags,
	}, nil
}
