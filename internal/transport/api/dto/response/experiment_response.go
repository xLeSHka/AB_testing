package response

import (
	"time"

	"backend/internal/domain/entities"
)

type ExperimentResponse struct {
	ID              string    `json:"id"`
	OwnerID         string    `json:"owner_id"`
	FlagKey         string    `json:"flag_key"`
	Description     string    `json:"description,omitempty"`
	Name            string    `json:"name"`
	Status          string    `json:"status"`
	Layer           string    `json:"layer,omitempty"`
	Version         int       `json:"version"`
	Salt            string    `json:"salt,omitempty"`
	Targeting       string    `json:"targeting,omitempty"`
	AudiencePercent float64   `json:"audience_percent"`
	Variants        []Variant `json:"variants"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
type Variant struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	Value     interface{} `json:"value"`
	Weight    float64     `json:"weight"`
	IsControl bool        `json:"is_control"`
}
type ListExperimentResponse struct {
	Experiments []ExperimentResponse `json:"experiments"`
	Total       int64                `json:"total"`
}
type ExperimentVersionResponse struct {
	ID             string      `json:"id"`
	ExperimentID   string      `json:"experiment_id"`
	Version        int         `json:"version"`
	Status         string      `json:"status"`
	ChangedBy      string      `json:"changed_by"`
	ChangedAt      time.Time   `json:"changed_at"`
	ConfigSnapshot interface{} `json:"config_snapshot"`
	ChangeReason   string      `json:"change_reason"`
}
type ListExperimentVersionsRequest struct {
	Versions []ExperimentVersionResponse `json:"versions"`
}
type TargetingField struct {
	Field     string `json:"field"`
	ValueType string `json:"value_type"`
}
type GetTargetingFieldsResponse struct {
	Fields []TargetingField `json:"fields"`
}
type DecisionResponse struct {
	ExperimentID string          `json:"experiment_id"`
	ApproverID   string          `json:"approver_id"`
	Version      int             `json:"version"`
	Decision     entities.Status `json:"decision"`
	Comment      string          `json:"comment"`
	CreatedAt    time.Time       `json:"created_at"`
}
type RuntimeDecideResponse struct {
	Value          interface{} `json:"value"`
	DecideID       string      `json:"decide_id"`
	ExperimenterID string      `json:"experimenter_id,omitempty"`
	Variant        string      `json:"variant,omitempty"`
}
type ListRuntimeDecidesRequest struct {
	Results []RuntimeDecideResponse `json:"results"`
}
