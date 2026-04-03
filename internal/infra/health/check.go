package health

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type Checker struct {
	redis         redis.UniversalClient
	clickHouse    clickhouse.Conn
	pg            *pgxpool.Pool
	cacheWarmedUp atomic.Bool
}

func NewChecker(redis redis.UniversalClient, pg *pgxpool.Pool, clickHouse clickhouse.Conn) *Checker {
	return &Checker{
		redis:      redis,
		pg:         pg,
		clickHouse: clickHouse,
	}
}

func (c *Checker) MarkCacheAsWarmed() {
	c.cacheWarmedUp.Store(true)
}

func (c *Checker) Check(ctx context.Context) (map[string]string, bool) {
	status := make(map[string]string)
	isReady := true
	var mu sync.Mutex
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		if err := c.pg.Ping(ctx); err != nil {
			mu.Lock()
			status["postgres"] = "down: " + err.Error()
			isReady = false
			mu.Unlock()
		} else {
			mu.Lock()
			status["postgres"] = "ok"
			mu.Unlock()
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		if err := c.redis.Ping(ctx).Err(); err != nil {
			mu.Lock()
			status["redis"] = "down: " + err.Error()
			isReady = false
			mu.Unlock()
		} else {
			mu.Lock()
			status["redis"] = "ok"
			mu.Unlock()
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		if err := c.clickHouse.Ping(ctx); err != nil {
			mu.Lock()
			status["clickhouse"] = "down: " + err.Error()
			isReady = false
			mu.Unlock()
		} else {
			mu.Lock()
			status["clickhouse"] = "ok"
			mu.Unlock()
		}
	}()
	if !c.cacheWarmedUp.Load() {
		mu.Lock()
		status["cache_warmup"] = "pending"
		isReady = false
		mu.Unlock()
	} else {
		mu.Lock()
		status["cache_warmup"] = "ok"
		mu.Unlock()
	}

	wg.Wait()
	return status, isReady
}
