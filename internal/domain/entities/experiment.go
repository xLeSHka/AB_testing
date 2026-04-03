package entities

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"backend/pkg/dsl"
)

type Status string

const (
	StatusDraft    Status = "draft"
	StatusInReview Status = "in_review"
	StatusApproved Status = "approved"
	StatusRunning  Status = "running"
	StatusPaused   Status = "paused"

	StatusCompleted Status = "completed"
	StatusArchived  Status = "archived"
	StatusRejected  Status = "rejected"
)

func (s Status) String() string {
	return string(s)
}

var Transitions map[Status][]Status = map[Status][]Status{
	StatusDraft:     {StatusInReview},
	StatusInReview:  {StatusApproved, StatusRejected, StatusDraft},
	StatusApproved:  {StatusRunning},
	StatusRunning:   {StatusCompleted, StatusPaused},
	StatusPaused:    {StatusRunning},
	StatusCompleted: {StatusArchived},
	StatusRejected:  {StatusDraft},
	StatusArchived:  {},
}

func (s Status) IsAllowedTransitionForApprover(target Status) bool {
	if s != StatusInReview {
		return false
	}
	//nolint:staticcheck
	allowed, _ := Transitions[s]
	for _, a := range allowed {
		if a == target {
			return true
		}
	}
	return false
}

func (s Status) IsAllowedTransition(target Status) bool {
	allowed, ok := Transitions[s]
	if !ok {
		return false
	}
	for _, a := range allowed {
		if a == target {
			return true
		}
	}
	return false
}

func (s Status) IsLocked() bool {
	return s == StatusRunning || s == StatusCompleted || s == StatusPaused || s == StatusArchived
}

type Experiment struct {
	ID             uuid.UUID    `json:"id" msgpack:"id"`
	OwnerID        uuid.UUID    `json:"owner_id" msgpack:"owner_id"`
	FlagKey        string       `json:"flag_key" msgpack:"flag_key"`
	Feature        *Feature     `json:"feature" msgpack:"feature"`
	Name           string       `json:"name" msgpack:"name"`
	Status         Status       `json:"status" msgpack:"status"`
	Description    string       `json:"description" msgpack:"description"`
	Salt           string       `json:"salt" msgpack:"salt"`
	Version        int          `json:"version" msgpack:"version"`
	LayerID        string       `json:"layer_id"`
	LayerStart     int          `json:"layer_start"`
	LayerEnd       int          `json:"layer_end"`
	AudiencePct    int          `json:"audience_pct" msgpack:"audience_pct"`
	Variants       []*Variant   `json:"variants" msgpack:"variants"`
	Guardrails     []*Guardrail `json:"guardrails,omitempty"`
	Metrics        []*Metric    `json:"metrics,omitempty"`
	TargetingRules string       `json:"targeting_rules" msgpack:"targeting_rules"`
	UpdatedAt      time.Time    `json:"updated_at" msgpack:"updated_at"`
	CreatedAt      time.Time    `json:"created_at" msgpack:"created_at"`
}

type Variant struct {
	ID        uuid.UUID   `json:"id" msgpack:"id"`
	Name      string      `json:"name" msgpack:"name"`
	Value     interface{} `json:"value" msgpack:"value"`
	ValueType ValueType   `json:"value_type" msgpack:"value_type"`
	Weight    int         `json:"weight" msgpack:"weight"`
	IsControl bool        `json:"is_control" msgpack:"is_control"`
}

func NewExperiment(userID uuid.UUID, feature *Feature, name, targetingRule, layerID string, layerStart, layerEnd int, description, salt string, audiencePct int, variants []*Variant, fields *TargetingField) (*Experiment, error) {
	varWeightSum := 0
	controlCount := 0
	if len(variants) < 1 {
		return nil, &DomainError{
			Err:     ErrInvalidValue,
			Message: "variants must have at least one variant",
		}
	}
	for _, variant := range variants {
		variant.ID = uuid.New()
		switch variant.Value.(type) {
		case float64, int, int64:
			variant.ValueType = FeatureTypeNumber
		case bool:
			variant.ValueType = FeatureTypeBool
		case string:
			variant.ValueType = FeatureTypeString
		default:
			variant.ValueType = FeatureTypeJSON
		}
		if variant.ValueType != feature.ValueType {
			return nil, &DomainError{
				Err:     ErrInvalidValue,
				Message: "variant value type must match feature value type",
			}
		}
		varWeightSum += variant.Weight
		if variant.IsControl {
			controlCount++
		}
	}
	if varWeightSum != audiencePct {
		return nil, &DomainError{
			Err:     ErrInvalidValue,
			Message: "variant weight must match audience percentage",
		}
	}
	if controlCount != 1 {
		return nil, &DomainError{
			Err:     ErrInvalidValue,
			Message: "only and at least one variant can be used at a time",
		}
	}
	dslFields := dsl.TargetingField{Fields: make(map[string]dsl.FieldType)}

	for k, v := range fields.Fields {
		dslFields.Fields[k] = dsl.FieldType(v)
	}
	if targetingRule != "" {
		if _, err := dsl.Parse(targetingRule, &dslFields); err != nil {
			return nil, &DomainError{
				Err:     ErrInvalidValue,
				Message: err.Error(),
			}
		}
	}
	if salt == "" {
		salt = uuid.New().String()
	}
	return &Experiment{
		ID:          uuid.New(),
		OwnerID:     userID,
		FlagKey:     feature.Key,
		Feature:     feature,
		Name:        name,
		Status:      StatusDraft,
		Description: description,
		Salt:        salt,
		Version:     1,
		LayerID:     layerID,
		LayerStart:  layerStart,
		LayerEnd:    layerEnd,

		AudiencePct:    audiencePct,
		Variants:       variants,
		TargetingRules: targetingRule,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}, nil
}

func (e *Experiment) UpdateAudiencePct(feature *Feature, layerID *string, layerStart, layerEnd, audiencePct *int, variants []*Variant) error {
	e.Feature = feature
	if layerStart != nil && layerEnd != nil && layerID != nil {
		e.LayerID = *layerID
		e.LayerStart = *layerStart
		e.LayerEnd = *layerEnd
	}
	if audiencePct != nil && variants == nil || audiencePct == nil && variants != nil {
		return &DomainError{
			Err:     ErrInvalidValue,
			Message: "audience and variants can be modified only together",
		}
	}
	if audiencePct != nil {
		e.AudiencePct = *audiencePct
	}
	if variants != nil {
		if len(variants) < 1 {
			return &DomainError{
				Err:     ErrInvalidValue,
				Message: "variants must have at least one variant",
			}
		}
		e.AudiencePct = *audiencePct
		varWeightSum := 0
		controlCount := 0
		for _, variant := range variants {
			switch variant.Value.(type) {
			case float64, int, int64:
				variant.ValueType = FeatureTypeNumber
			case bool:
				variant.ValueType = FeatureTypeBool
			case string:
				variant.ValueType = FeatureTypeString
			default:
				variant.ValueType = FeatureTypeJSON
			}
			if variant.ValueType != e.Feature.ValueType {
				return &DomainError{
					Err:     ErrInvalidValue,
					Message: "variant value type must match feature value type",
				}
			}
			varWeightSum += variant.Weight
			if variant.IsControl {
				controlCount++
			}
		}
		if varWeightSum != *audiencePct {
			return &DomainError{
				Err:     ErrInvalidValue,
				Message: "variant weight must match audience percentage",
			}
		}
		if controlCount != 1 {
			return &DomainError{
				Err:     ErrInvalidValue,
				Message: "only and at least one variant can be used at a time",
			}
		}
	}
	e.UpdatedAt = time.Now()
	e.Version++
	return nil
}

//nolint:cyclop
func (e *Experiment) UpdateExperiment(feature *Feature, targetingRule, layerID *string, layerStart, layerEnd, audiencePct *int, variants []*Variant, fields *TargetingField) error {
	e.Feature = feature
	if e.Status.IsLocked() {
		if targetingRule != nil || audiencePct != nil || variants != nil {
			return &DomainError{
				Err:     ErrLocked,
				Message: "experiment cannot be modified while running or paused",
			}
		}
	}
	if layerStart != nil && layerEnd != nil && layerID != nil {
		e.LayerID = *layerID
		e.LayerStart = *layerStart
		e.LayerEnd = *layerEnd
	}
	if audiencePct != nil && variants == nil || audiencePct == nil && variants != nil {
		return &DomainError{
			Err:     ErrInvalidValue,
			Message: "audience and variants can be modified only together",
		}
	}
	if audiencePct != nil {
		e.AudiencePct = *audiencePct
	}
	if variants != nil {
		if len(variants) < 1 {
			return &DomainError{
				Err:     ErrInvalidValue,
				Message: "variants must have at least one variant",
			}
		}
		e.AudiencePct = *audiencePct
		varWeightSum := 0
		controlCount := 0
		for _, variant := range variants {
			switch variant.Value.(type) {
			case float64, int, int64:
				variant.ValueType = FeatureTypeNumber
			case bool:
				variant.ValueType = FeatureTypeBool
			case string:
				variant.ValueType = FeatureTypeString
			default:
				variant.ValueType = FeatureTypeJSON
			}
			if variant.ValueType != e.Feature.ValueType {
				return &DomainError{
					Err:     ErrInvalidValue,
					Message: "variant value type must match feature value type",
				}
			}
			varWeightSum += variant.Weight
			if variant.IsControl {
				controlCount++
			}
		}
		if varWeightSum != *audiencePct {
			return &DomainError{
				Err:     ErrInvalidValue,
				Message: "variant weight must match audience percentage",
			}
		}
		if controlCount != 1 {
			return &DomainError{
				Err:     ErrInvalidValue,
				Message: "only and at least one variant can be used at a time",
			}
		}
	}
	if targetingRule != nil {
		if *targetingRule != "" {
			dslFields := dsl.TargetingField{Fields: make(map[string]dsl.FieldType)}

			for k, v := range fields.Fields {
				dslFields.Fields[k] = dsl.FieldType(v)
			}
			if _, err := dsl.Parse(*targetingRule, &dslFields); err != nil {
				return &DomainError{
					Err:     ErrInvalidValue,
					Message: err.Error(),
				}
			}
		}
	}
	e.UpdatedAt = time.Now()
	e.Version++
	return nil
}

func (e *Experiment) ChangeName(name string) {
	e.Name = name
	e.UpdatedAt = time.Now()
}

func (e *Experiment) ChangeDescription(description string) {
	e.Description = description
	e.UpdatedAt = time.Now()
}

func (e *Experiment) SetStatus(newStatus Status) error {
	if !e.Status.IsAllowedTransition(newStatus) {
		return &DomainError{
			Err:     ErrInvalidValue,
			Message: fmt.Sprintf("cannot change status from %s to %s", e.Status, newStatus),
		}
	}
	e.Status = newStatus
	e.UpdatedAt = time.Now()
	return nil
}

func (e *Experiment) UpdateSalt(salt string) error {
	if e.Status.IsLocked() {
		return &DomainError{
			Err:     ErrLocked,
			Message: "experiment cannot be modified while running or paused",
		}
	}
	e.Salt = salt
	e.UpdatedAt = time.Now()
	e.Version++
	return nil
}

type ExperimentVersion struct {
	ID             uuid.UUID
	ExperimentID   uuid.UUID
	Version        int
	Status         Status
	ChangedBy      uuid.UUID
	ChangedAt      time.Time
	ConfigSnapshot interface{}
	ChangeReason   string
}
type Layer struct {
	Layer       string
	Description string
	CreatedAt   time.Time
}
