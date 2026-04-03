package hasher

//nolint:gosec
import (
	"fmt"

	"github.com/twmb/murmur3"

	"backend/internal/domain/entities"
	"backend/internal/infra/config"
)

type Hasher struct {
	globalSalt       string
	globalHoldoutPct int
}

func NewHasher(config *config.Config) *Hasher {
	return &Hasher{
		globalSalt:       config.GlobalSalt,
		globalHoldoutPct: config.GlobalHoldoutPct,
	}
}

func (h *Hasher) GetVariant(
	subjectID string,
	experiment *entities.Experiment,
) (variant *entities.Variant, err error) {
	if len(experiment.Variants) == 0 {
		return nil, fmt.Errorf("no variants provided")
	}

	totalWeight := 0
	for _, v := range experiment.Variants {
		totalWeight += v.Weight
	}

	if totalWeight == 0 {
		return nil, fmt.Errorf("total weight is zero")
	}

	//nolint:gosec
	bucket := h.CalculateBucket(subjectID, experiment.Salt, experiment.LayerID)
	if experiment.LayerID != "" {
		if bucket < experiment.LayerStart || bucket >= experiment.LayerEnd {
			return nil, nil
		}
		bucket = h.CalculateBucket(subjectID, experiment.Salt, "")

	}
	if bucket >= totalWeight {
		return nil, nil
	}
	cumulative := 0

	for _, v := range experiment.Variants {
		cumulative += v.Weight
		if bucket < cumulative {
			return v, nil
		}
	}

	return nil, nil
}

func (h *Hasher) CalculateBucket(subjectID, salt, layerID string) int {
	var hashInput string
	if layerID != "" {
		hashInput = fmt.Sprintf("%s:%s", subjectID, layerID)
	} else {
		hashInput = fmt.Sprintf("%s:%s", subjectID, salt)
	}
	hashValue := murmur3.Sum32([]byte(hashInput))
	return int(hashValue % 10000)
}

func (h *Hasher) IsSubjectGlobalHoldout(subjectID string) bool {
	hashInput := fmt.Sprintf("%s:%s", subjectID, h.globalSalt)
	//nolint:gosec
	hashValue := murmur3.Sum32([]byte(hashInput))

	hashInt := int(hashValue % 10000)
	return hashInt < h.globalHoldoutPct
}
