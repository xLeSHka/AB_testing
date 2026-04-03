package tests

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	tcKafka "github.com/testcontainers/testcontainers-go/modules/kafka"
	tcPostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	tcRedis "github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/wait"

	config2 "backend/internal/infra/config"
)

var sharedCfg *config2.Config

func TestMain(m *testing.M) {
	ctx := context.Background()

	cfg, stopContainers, err := startContainers(ctx)
	if err != nil {
		log.Fatalf("не удалось запустить контейнеры: %v", err)
	}

	sharedCfg = cfg

	exitCode := m.Run()

	stopContainers()

	os.Exit(exitCode)
}

func startContainers(ctx context.Context) (*config2.Config, func(), error) {
	cfg := baseTestConfig()

	pgC, err := tcPostgres.Run(ctx,
		"postgres:16-alpine",
		tcPostgres.WithDatabase(cfg.DbName),
		tcPostgres.WithUsername(cfg.DbUser),
		tcPostgres.WithPassword(cfg.DbPassword),
		tcPostgres.BasicWaitStrategies(),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("postgres: %w", err)
	}

	pgHost, err := pgC.Host(ctx)
	if err != nil {
		_ = testcontainers.TerminateContainer(pgC)
		return nil, nil, fmt.Errorf("postgres host: %w", err)
	}
	pgPort, err := pgC.MappedPort(ctx, "5432")
	if err != nil {
		_ = testcontainers.TerminateContainer(pgC)
		return nil, nil, fmt.Errorf("postgres port: %w", err)
	}

	cfg.DbHost = pgHost
	cfg.DbPort = pgPort.Int()
	cfg.DbUrl = fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=disable",
		cfg.DbUser, cfg.DbPassword, cfg.DbHost, cfg.DbPort, cfg.DbName,
	)

	redisC, err := tcRedis.Run(ctx,
		"redis:7-alpine",
		testcontainers.WithWaitStrategy(
			wait.ForListeningPort("6379/tcp"),
			wait.ForLog("Ready to accept connections"),
		),
	)
	if err != nil {
		_ = testcontainers.TerminateContainer(pgC)
		return nil, nil, fmt.Errorf("redis: %w", err)
	}

	redisConnStr, err := redisC.ConnectionString(ctx)
	if err != nil {
		_ = testcontainers.TerminateContainer(pgC)
		_ = testcontainers.TerminateContainer(redisC)
		return nil, nil, fmt.Errorf("redis connection string: %w", err)
	}

	cfg.ClusterAddrs = []string{redisConnStr[len("redis://"):]}

	chC, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "clickhouse/clickhouse-server:26.1",
			ExposedPorts: []string{"9000/tcp", "8123/tcp"},
			Env: map[string]string{
				"CLICKHOUSE_DB":                        cfg.ClickHouseDatabase,
				"CLICKHOUSE_USER":                      cfg.ClickHouseUsername,
				"CLICKHOUSE_PASSWORD":                  cfg.ClickHousePassword,
				"CLICKHOUSE_DEFAULT_ACCESS_MANAGEMENT": "1",
			},
			WaitingFor: wait.ForHTTP("/ping").
				WithPort("8123/tcp").
				WithStatusCodeMatcher(func(status int) bool {
					return status == http.StatusOK
				}).
				WithStartupTimeout(120 * time.Second).
				WithPollInterval(2 * time.Second),
		},
		Started: true,
	})
	if err != nil {
		_ = testcontainers.TerminateContainer(pgC)
		_ = testcontainers.TerminateContainer(redisC)
		return nil, nil, fmt.Errorf("clickhouse: %w", err)
	}

	chHost, err := chC.Host(ctx)
	if err != nil {
		_ = testcontainers.TerminateContainer(pgC)
		_ = testcontainers.TerminateContainer(redisC)
		_ = testcontainers.TerminateContainer(chC)
		return nil, nil, fmt.Errorf("clickhouse host: %w", err)
	}
	chPort, err := chC.MappedPort(ctx, "9000")
	if err != nil {
		_ = testcontainers.TerminateContainer(pgC)
		_ = testcontainers.TerminateContainer(redisC)
		_ = testcontainers.TerminateContainer(chC)
		return nil, nil, fmt.Errorf("clickhouse port: %w", err)
	}

	cfg.ClickHouseHost = chHost
	cfg.ClickHousePort = chPort.Int()

	kafkaC, err := tcKafka.Run(ctx,
		"confluentinc/cp-kafka:7.7.7",
		tcKafka.WithClusterID("test-cluster"),
		testcontainers.WithWaitStrategy(
			wait.ForListeningPort("9093/tcp").
				WithStartupTimeout(90*time.Second),
		),
	)
	if err != nil {
		_ = testcontainers.TerminateContainer(pgC)
		_ = testcontainers.TerminateContainer(redisC)
		_ = testcontainers.TerminateContainer(chC)
		return nil, nil, fmt.Errorf("kafka: %w", err)
	}

	brokers, err := kafkaC.Brokers(ctx)
	if err != nil {
		_ = testcontainers.TerminateContainer(pgC)
		_ = testcontainers.TerminateContainer(redisC)
		_ = testcontainers.TerminateContainer(chC)
		_ = testcontainers.TerminateContainer(kafkaC)
		return nil, nil, fmt.Errorf("kafka brokers: %w", err)
	}
	cfg.Brokers = brokers

	prometheusC, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "prom/prometheus:v2.51.2",
			ExposedPorts: []string{"9090/tcp"},
			Cmd: []string{
				"--config.file=/etc/prometheus/prometheus.yml",
				"--storage.tsdb.path=/prometheus",
				"--web.enable-lifecycle",
				"--storage.tsdb.retention.time=2h",
			},
			WaitingFor: wait.ForHTTP("/-/ready").
				WithPort("9090/tcp").
				WithStatusCodeMatcher(func(status int) bool {
					return status == http.StatusOK
				}).
				WithStartupTimeout(60 * time.Second).
				WithPollInterval(1 * time.Second),
		},
		Started: true,
	})
	if err != nil {
		if prometheusC != nil {
			logs, logErr := prometheusC.Logs(ctx)
			if logErr == nil {
				b, _ := io.ReadAll(logs)
				log.Printf("Prometheus logs: %s", string(b))
			}
		}
		_ = testcontainers.TerminateContainer(pgC)
		_ = testcontainers.TerminateContainer(redisC)
		_ = testcontainers.TerminateContainer(chC)
		_ = testcontainers.TerminateContainer(kafkaC)
		return nil, nil, fmt.Errorf("prometheus: %w", err)
	}

	promHost, err := prometheusC.Host(ctx)
	if err != nil {
		_ = testcontainers.TerminateContainer(pgC)
		_ = testcontainers.TerminateContainer(redisC)
		_ = testcontainers.TerminateContainer(chC)
		_ = testcontainers.TerminateContainer(kafkaC)
		_ = testcontainers.TerminateContainer(prometheusC)
		return nil, nil, fmt.Errorf("prometheus host: %w", err)
	}
	promPort, err := prometheusC.MappedPort(ctx, "9090")
	if err != nil {
		_ = testcontainers.TerminateContainer(pgC)
		_ = testcontainers.TerminateContainer(redisC)
		_ = testcontainers.TerminateContainer(chC)
		_ = testcontainers.TerminateContainer(kafkaC)
		_ = testcontainers.TerminateContainer(prometheusC)
		return nil, nil, fmt.Errorf("prometheus port: %w", err)
	}

	cfg.PrometheusURL = fmt.Sprintf("http://%s:%d", promHost, promPort.Int())
	stopAll := func() {
		containers := map[string]testcontainers.Container{
			"postgres":   pgC,
			"redis":      redisC,
			"clickhouse": chC,
			"kafka":      kafkaC,
			"prometheus": prometheusC,
		}
		for name, c := range containers {
			if err := testcontainers.TerminateContainer(c); err != nil {
				log.Printf("ошибка остановки %s: %v", name, err)
			}
		}
	}

	return cfg, stopAll, nil
}
