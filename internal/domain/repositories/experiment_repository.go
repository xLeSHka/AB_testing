package repositories

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/domain/entities"
	queries "backend/internal/infra/postgres/sqlc"
)

type ExperimentRepository interface {
	Create(ctx context.Context, experiment *entities.Experiment) error
	Update(ctx context.Context, experiment, experimentSnapshot *entities.Experiment, changedBy uuid.UUID, changeReason string) error
	GetByID(ctx context.Context, id uuid.UUID) (*entities.Experiment, error)
	GetAll(ctx context.Context, filter entities.PaginationFilter, status string) ([]*entities.Experiment, error)
	GetAllTargetingFields(ctx context.Context) (*entities.TargetingField, error)
	GetTotal(ctx context.Context) (int64, error)
	AddTargetingField(ctx context.Context, targetingField *entities.TargetingField) error
	RemoveTargetingField(ctx context.Context, fields []string) error
	GetAllExperimentVersions(ctx context.Context, experimentID, changedBy uuid.UUID) ([]*entities.ExperimentVersion, error)
	GetExperimentVersion(ctx context.Context, id, experimentID uuid.UUID) (*entities.ExperimentVersion, error)
	GetActiveExperiments(ctx context.Context) ([]*entities.Experiment, error)
	GetActiveByKey(ctx context.Context, key string) (*entities.Experiment, error)
	GetLayerSegments(ctx context.Context, layerID string, id uuid.UUID) ([]queries.GetLayerSegmentsRow, error)

	GetActiveWithGuardrails(ctx context.Context) ([]*entities.Experiment, error)
	RollbackToControl(ctx context.Context, experiment *entities.Experiment, userID uuid.UUID, reason string) error
	GetControlVariant(ctx context.Context, experimentID uuid.UUID) (*entities.Variant, error)
}
