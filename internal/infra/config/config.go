package config

import (
	"errors"
	"fmt"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	ServerPort int    `env:"SERVER_PORT" env-default:"8080"`
	ServerHost string `env:"SERVER_HOST" env-default:"localhost"`
	ServerUrl  string

	TelegramBotToken string `env:"TELEGRAM_BOT_TOKEN" env-default:""`

	ClickHouseHost     string `env:"CLICKHOUSE_HOST" env-default:"localhost"`
	ClickHousePort     int    `env:"CLICKHOUSE_PORT" env-default:"9000"`
	ClickHousePassword string `env:"CLICKHOUSE_PASSWORD" env-default:"clickhouse"`
	ClickHouseUsername string `env:"CLICKHOUSE_USERNAME" env-default:"clickhouse"`
	ClickHouseDatabase string `env:"CLICKHOUSE_DATABASE" env-default:"abtesting"`

	DbUrl string

	DbHost     string `env:"DB_HOST" env-default:"localhost"`
	DbPort     int    `env:"DB_PORT" env-default:"5432"`
	DbPassword string `env:"DB_PASSWORD" env-default:"postgres"`
	DbUser     string `env:"DB_USER" env-default:"postgres"`
	DbName     string `env:"DB_NAME" env-default:"antifraud"`

	BatchSize        int    `env:"BATCH_SIZE" env-default:"500"`
	WindowMinute     int    `env:"WINDOW_MINUTE" env-default:"5"`
	GlobalSalt       string `env:"GLOBAL_SALT" env-default:"global_salt"`
	GlobalHoldoutPct int    `env:"GLOBAL_HOLDOUT_PCT" env-default:"1000"`

	AdminEmail    string `env:"ADMIN_EMAIL" env-default:"admin@tbank.ru"`
	AdminPassword string `env:"ADMIN_PASSWORD" env-default:"admiN1234!"`
	AdminFullname string `env:"ADMIN_FULLNAME" env-default:"admin"`

	RandomSecret string `env:"RANDOM_SECRET" env-default:"Jf/ZpZSxfMWnOexP48Mp1z200jd+8BVZ7ws6Uw5Jp/w="`

	Debug  bool `end:"DEBUG" env-default:"false"`
	IsTest bool `env:"IS_TEST" env-default:"false"`

	ClusterAddrs      []string      `env:"REDIS_CLUSTER_ADDRS" env-separator:"," env-default:"localhost:6379"`
	RedisDB           int           `env:"REDIS_DB" env-default:"0"`
	PoolSize          int           `env:"REDIS_POOL_SIZE" env-default:"20"`
	MinIdleConns      int           `env:"REDIS_MIN_IDLE_CONNS" env-default:"5"`
	DialTimeout       time.Duration `env:"REDIS_DIAL_TIMEOUT" env-default:"3s"`
	ReadTimeout       time.Duration `env:"REDIS_READ_TIMEOUT" env-default:"1s"`
	WriteTimeout      time.Duration `env:"REDIS_WRITE_TIMEOUT" env-default:"1s"`
	LocalCacheSize    int           `env:"REDIS_LOCAL_CACHE_SIZE" env-default:"10000"`
	LocalCacheTTL     time.Duration `env:"REDIS_LOCAL_CACHE_TTL" env-default:"3m"`
	EventTypeCacheTTL time.Duration `env:"REDIS_EVENT_TYPE_CACHE_TTL" env-default:"10m"`
	ExposureTTL       time.Duration `env:"REDIS_EXPOSURE_TTL" env-default:"168h"`

	SmtpHost     string `env:"SMTP_HOST" env-default:"smtp.gmail.com"`
	SmtpUsername string `env:"SMTP_USERNAME" env-default:""`
	SmtpPassword string `env:"SMTP_PASSWORD" env-default:""`
	SmtpFrom     string `env:"SMTP_FROM" env-default:""`

	Brokers              []string      `env:"KAFKA_BROKERS" env-separator:"," env-default:"localhost:9092"`
	ProducerBatchTimeout time.Duration `env:"KAFKA_PRODUCER_BATCH_TIMEOUT" env-default:"5ms"`

	PrometheusURL string `env:"PROMETHEUS_URL" env-default:"http://localhost:9090"`

	GrafanaURL          string `env:"GRAFANA_URL" env-default:"http://localhost:3000"`
	MetricsDashboardUID string `env:"GRAFANA_METRICS_DASHBOARD_UID" env-default:"exp-custom-metrics"`

	SlackToken             string        `env:"SLACK_TOKEN" env-default:""`
	IsControl              bool          `env:"IS_CONTROL" env-default:"false"`
	IsEvent                bool          `env:"IS_EVENT" env-default:"false"`
	IsNotif                bool          `env:"IS_NOTIF" env-default:"false"`
	NotificationBackendURL string        `env:"NOTIFICATION_BACKEND_URL" env-default:"http://notif_backend:8080"`
	RampDuration           time.Duration `env:"RAMP_DURATION" env-default:"10s"`
	GuardRailDuration      time.Duration `env:"GUARDRAIL_DURATION" env-default:"15s"`
}

func NewConfig() (*Config, error) {
	var cfg Config
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, err
	}
	cfg.DbUrl = fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable", cfg.DbUser, cfg.DbPassword, cfg.DbHost, cfg.DbPort, cfg.DbName)
	if cfg.RandomSecret == "" {
		return nil, errors.New("RANDOM_SECRET is REQUIRED not to be null")
	}
	cfg.ServerUrl = fmt.Sprintf("%s:%d", cfg.ServerHost, cfg.ServerPort)
	if len(cfg.Brokers) == 0 {
		return nil, fmt.Errorf("KAFKA_BROKERS must not be empty")
	}
	if len(cfg.ClusterAddrs) == 0 {
		return nil, fmt.Errorf("REDIS_CLUSTER_ADDRS must not be empty when REDIS_MODE=cluster")
	}
	if cfg.SlackToken == "" {
		return nil, errors.New("slack token is required")
	}
	if cfg.TelegramBotToken == "" {
		return nil, errors.New("telegram token is required")
	}
	if cfg.SmtpPassword == "" {
		return nil, errors.New("smtp password is required")
	}
	if cfg.SmtpHost == "" {
		return nil, errors.New("smtp host is required")
	}
	if cfg.SmtpFrom == "" {
		return nil, errors.New("smtp from is required")
	}
	if cfg.SmtpUsername == "" {
		return nil, errors.New("smtp username is required")
	}
	return &cfg, nil
}
