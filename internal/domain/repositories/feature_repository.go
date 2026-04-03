package repositories

import (
	"context"

	"github.com/google/uuid"

	"backend/internal/domain/entities"
)

type FeatureRepository interface {
	Create(ctx context.Context, feature *entities.Feature) (*entities.Feature, error)
	Update(ctx context.Context, feature *entities.Feature) (*entities.Feature, error)
	GetByKey(ctx context.Context, key string) (*entities.Feature, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entities.Feature, error)
	GetAll(ctx context.Context, filter entities.PaginationFilter) ([]*entities.Feature, error)
	GetTotal(ctx context.Context) (int64, error)
	GetAllFeatures(ctx context.Context) ([]*entities.Feature, error)
}
