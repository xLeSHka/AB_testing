package response

import (
	"time"
)

type FeatureResponse struct {
	ID           string      `json:"id"`
	Key          string      `json:"key"`
	Description  string      `json:"description,omitempty"`
	ValueType    string      `json:"value_type"`
	DefaultValue interface{} `json:"default_value"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}
type ListFeatureResponse struct {
	Features []FeatureResponse `json:"features"`
	Total    int64             `json:"total"`
}
