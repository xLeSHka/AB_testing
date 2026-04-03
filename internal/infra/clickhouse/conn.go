package clickhouse

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"go.uber.org/fx"

	prod_26_ind1 "backend"
	"backend/internal/infra/config"
	"backend/internal/infra/logger"
)

func New(lc fx.Lifecycle,
	l *logger.Logger,
	cfg *config.Config,
) (clickhouse.Conn, error) {
	clickhouseOpt := &clickhouse.Options{
		Addr: []string{fmt.Sprintf("%s:%d", cfg.ClickHouseHost, cfg.ClickHousePort)},
		Auth: clickhouse.Auth{
			Database: cfg.ClickHouseDatabase,
			Username: cfg.ClickHouseUsername,
			Password: cfg.ClickHousePassword,
		},

		Settings: clickhouse.Settings{
			"max_execution_time": 60,
		},
		Compression: &clickhouse.Compression{
			Method: clickhouse.CompressionLZ4,
		},
		DialTimeout:     time.Second * 10,
		ReadTimeout:     time.Second * 60,
		MaxOpenConns:    20,
		MaxIdleConns:    20,
		ConnMaxLifetime: time.Hour,
		ClientInfo: clickhouse.ClientInfo{
			Products: []struct {
				Name    string
				Version string
			}{
				{Name: "AB'prod", Version: "1.0"},
			},
		},
	}
	if cfg.Debug {
		clickhouseOpt.Debug = true
		clickhouseOpt.Debugf = func(format string, v ...any) {
			rawMsg := fmt.Sprintf(format, v...)
			cleanMsg := strings.Join(strings.Fields(rawMsg), " ")
			l.Debugf("clickhouse: %s", cleanMsg)
		}
	} else {
		clickhouseOpt.Debug = false
		clickhouseOpt.Debugf = nil
	}
	conn, err := clickhouse.Open(clickhouseOpt)
	if err != nil {
		return nil, err
	}
	ctxWithCancel, cancel := context.WithCancel(context.Background())
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			err = conn.Ping(ctxWithCancel)
			if err != nil {
				l.Errorf("failed to ping clickhouse: %v", err)
				cancel()
				return err
			}
			if cfg.IsControl {
				return RunMigrations(ctx, l, conn)
			}
			return nil
		},
		OnStop: func(ctx context.Context) error {
			cancel()
			err := conn.Close()
			if err != nil {
				return err
			}
			l.Info("db connection closed")
			return nil
		},
	})
	return conn, nil
}

func RunMigrations(ctx context.Context, logger *logger.Logger, conn clickhouse.Conn) error {
	if err := conn.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations
	(
	    version UInt64,
	    applied_at DateTime DEFAULT now()
	)
	ENGINE = MergeTree()
	ORDER BY version
	`); err != nil {
		return err
	}

	rows, err := conn.Query(ctx, `SELECT version FROM schema_migrations`)
	if err != nil {
		return err
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Error(err)
		}
	}()

	applied := map[uint64]struct{}{}
	for rows.Next() {
		var v uint64
		if err := rows.Scan(&v); err != nil {
			return err
		}
		applied[v] = struct{}{}
	}

	entries, err := prod_26_ind1.ClickHouseMigrations.ReadDir("sql/migrations/clickhouse")
	if err != nil {
		return err
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	for _, entry := range entries {
		parts := strings.Split(entry.Name(), "_")
		if len(parts) == 0 {
			continue
		}

		version, err := strconv.ParseUint(parts[0], 10, 64)
		if err != nil {
			continue
		}

		if _, ok := applied[version]; ok {
			continue
		}

		sqlBytes, err := prod_26_ind1.ClickHouseMigrations.ReadFile("sql/migrations/clickhouse/" + entry.Name())
		if err != nil {
			return err
		}

		statements := strings.Split(string(sqlBytes), ";")

		for _, stmt := range statements {
			stmt = strings.TrimSpace(stmt)

			if stmt == "" {
				continue
			}

			if err := conn.Exec(ctx, stmt); err != nil {
				return fmt.Errorf("migration %d failed on statement: %w", version, err)
			}
		}

		if err := conn.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES (?)`, version); err != nil {
			return err
		}

		logger.Infof("Applied ClickHouse migration: %s", entry.Name())
	}
	return nil
}
