package repositories

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/domain/entities"
)

type LearningRepository interface {
	Create(ctx context.Context, l *entities.ExperimentLearning) error
	GetByExperimentID(ctx context.Context, experimentID uuid.UUID) (*entities.ExperimentLearning, error)
	Update(ctx context.Context, l *entities.ExperimentLearning) error
	FindSimilar(ctx context.Context, id uuid.UUID, limit *int) ([]*entities.ExperimentLearning, error)
	GetLearningVersion(ctx context.Context, id, experimentID uuid.UUID) (*entities.LearningVersion, error)
	GetLearningVersions(ctx context.Context, experimentID, changedBy uuid.UUID, filter entities.PaginationFilter) ([]*entities.LearningVersion, error)
	GetTotalVersions(ctx context.Context, id, experimentId uuid.UUID) (int64, error)
}
