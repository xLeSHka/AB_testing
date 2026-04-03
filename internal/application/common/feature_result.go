package common

import (
	"time"

	"github.com/google/uuid"

	"backend/internal/domain/entities"
)

type FeatureResult struct {
	ID           uuid.UUID
	Key          string
	Description  string
	ValueType    entities.ValueType
	DefaultValue interface{}
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
