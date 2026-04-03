package common

import (
	"time"

	"github.com/google/uuid"

	"backend/internal/domain/entities"
)

type ExperimentResult struct {
	ID              uuid.UUID
	OwnerID         uuid.UUID
	FlagKey         string
	Name            string
	Status          entities.Status
	Salt            string
	Version         int
	LayerID         string
	Targeting       string
	Description     string
	Variants        []*entities.Variant
	AudiencePercent float64
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
type ExperimentVersionResult struct {
	ID             uuid.UUID
	ExperimentID   uuid.UUID
	Version        int
	Status         entities.Status
	ChangedBy      uuid.UUID
	ChangedAt      time.Time
	ConfigSnapshot interface{}
	ChangeReason   string
}
type TargetingFieldResult struct {
	Fields map[string]entities.FieldType
}
type RuntimeDecideResult struct {
	Value        interface{}
	DecideID     string
	ExperimentID *uuid.UUID
	Variant      *string
}
