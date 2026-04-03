package repositories

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/domain/entities"
)

type GuardrailRepository interface {
	Create(ctx context.Context, guardrail *entities.Guardrail) error
	GetByID(ctx context.Context, id, expID uuid.UUID) (*entities.Guardrail, error)
	GetByExperiment(ctx context.Context, expID uuid.UUID, enabled *bool) ([]*entities.Guardrail, error)
	Update(ctx context.Context, guardrail *entities.Guardrail) error
	Delete(ctx context.Context, id, experimentID uuid.UUID) error
	RecordIncident(ctx context.Context, incident *entities.GuardrailIncident) error
	GetIncidents(ctx context.Context, expID uuid.UUID, filter entities.PaginationFilter) ([]*entities.GuardrailIncident, error)
	GetIncidentsTotal(ctx context.Context, expID uuid.UUID) (int64, error)
}
