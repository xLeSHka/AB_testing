package tests

import (
	"log"
	"os"
	"testing"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/labstack/echo/v4"
	"go.uber.org/fx"
	"go.uber.org/fx/fxtest"

	"backend/app"
	config2 "backend/internal/infra/config"
	"backend/internal/infra/logger"
)

func newControlApp(t *testing.T, cfg *config2.Config) (*echo.Echo, func()) {
	t.Helper()

	var e *echo.Echo
	logger, err := logger.NewLogger(cfg)
	if err != nil {
		t.Fatal(err)
	}
	fxApp := fxtest.New(t,

		fx.Supply(cfg),
		fx.Supply(logger),
		app.ControlApp,

		fx.Populate(&e),
	)

	fxApp.RequireStart()

	stop := func() {
		fxApp.RequireStop()
	}

	return e, stop
}

func baseTestConfig() *config2.Config {
	cfg := &config2.Config{}
	err := cleanenv.ReadEnv(cfg)
	if err != nil {
		panic(err)
	}
	if cfg.SlackToken == "" {
		log.Println("slack token is required")
	}
	if cfg.TelegramBotToken == "" {
		log.Println("telegram token is required")
	}
	if cfg.SmtpPassword == "" {
		log.Println("smtp password is required")
	}
	if cfg.SmtpHost == "" {
		log.Println("smtp host is required")
	}
	if cfg.SmtpFrom == "" {
		log.Println("smtp from is required")
	}
	if cfg.SmtpUsername == "" {
		log.Println("smtp username is required")
	}
	slackIdentifier := os.Getenv("SLACK_IDENTIFIER")
	if slackIdentifier == "" {
		log.Println("slack identifier is required")
	}
	emailIdentifier := os.Getenv("EMAIL_IDENTIFIER")
	if emailIdentifier == "" {
		log.Println("email identifier is required")
	}
	telegramIdentifier := os.Getenv("TELEGRAM_IDENTIFIER")
	if telegramIdentifier == "" {
		log.Println("telegram identifier is required")
	}
	return &config2.Config{
		ServerPort: 8080,
		ServerHost: "localhost",

		DbName:     "testing",
		DbUser:     "testing",
		DbPassword: "testing",

		ClickHouseDatabase: "abtesting",
		ClickHouseUsername: "testing",
		ClickHousePassword: "testing",
		RedisDB:            0,
		PoolSize:           5,
		MinIdleConns:       1,
		DialTimeout:        3 * time.Second,
		ReadTimeout:        1 * time.Second,
		WriteTimeout:       1 * time.Second,
		LocalCacheSize:     1000,
		LocalCacheTTL:      3 * time.Minute,
		EventTypeCacheTTL:  10 * time.Minute,
		ExposureTTL:        168 * time.Hour,

		ProducerBatchTimeout: 5 * time.Millisecond,

		BatchSize:        100,
		WindowMinute:     5,
		GlobalSalt:       "test_salt",
		GlobalHoldoutPct: 1000,

		AdminEmail:    "admin@example.com",
		AdminPassword: "admiN1234!",
		AdminFullname: "admin",

		RandomSecret:        "dGVzdHNlY3JldDEyMzQ1Njc4OTAxMjM0NQ==",
		Debug:               true,
		IsTest:              true,
		PrometheusURL:       "http://localhost:9090",
		GrafanaURL:          "http://localhost:3000",
		MetricsDashboardUID: "exp-custom-metrics",

		IsControl:         true,
		IsEvent:           false,
		SlackToken:        cfg.SlackToken,
		SmtpHost:          cfg.SmtpHost,
		SmtpUsername:      cfg.SmtpUsername,
		SmtpPassword:      cfg.SmtpPassword,
		SmtpFrom:          cfg.SmtpFrom,
		TelegramBotToken:  cfg.TelegramBotToken,
		RampDuration:      cfg.RampDuration,
		GuardRailDuration: cfg.GuardRailDuration,
	}
}
