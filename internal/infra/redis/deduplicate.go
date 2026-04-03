package redis

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"

	"backend/internal/domain/entities"
	"backend/internal/infra/config"
	"backend/internal/infra/logger"
)

type Deduplicate struct {
	client       redis.UniversalClient
	logger       *logger.Logger
	windowMinute int
}

func NewDeduplicate(rdb redis.UniversalClient, logger *logger.Logger, config *config.Config) *Deduplicate {
	client := &Deduplicate{
		client:       rdb,
		logger:       logger,
		windowMinute: config.WindowMinute,
	}
	return client
}

func (c *Deduplicate) Deduplicate(ctx context.Context, events []*entities.Event) (map[string]bool, error) {
	l := ctx.Value("logger")
	var log *logger.Logger
	if l != nil {
		log = l.(*logger.Logger)
	} else {
		log = c.logger
	}
	pipe := c.client.Pipeline()
	result := make(map[string]bool)

	for _, event := range events {
		key := event.GenerateIdempotencyKey()
		ttl := time.Duration(2*c.windowMinute) * time.Minute
		pipe.SetNX(ctx, key, true, ttl)
	}

	cmds, err := pipe.Exec(ctx)
	if err != nil {
		log.Errorf("failed to deduplicate events: %s", err.Error())
		return nil, err
	}
	for i, cmd := range cmds {
		bollCmd, ok := cmd.(*redis.BoolCmd)
		if !ok {
			continue
		}
		isNew := bollCmd.Val()
		result[events[i].DecideID] = !isNew
	}
	return result, nil
}
