package app

import (
	"go.uber.org/fx"

	"backend/internal/application/interfaces"
	"backend/internal/application/services"
	"backend/internal/domain/repositories"
	"backend/internal/infra/clickhouse"
	"backend/internal/infra/health"
	"backend/internal/infra/kafka"
	"backend/internal/infra/postgres"
	"backend/internal/infra/redis"
	"backend/internal/infra/server"
	"backend/internal/infra/validate"
	"backend/internal/transport/api/handlers/event"
	"backend/internal/transport/api/middlewares"
	"backend/pkg/hasher"
)

var EventRepository = fx.Module("repositories",
	fx.Provide(
		fx.Annotate(
			clickhouse.NewClickHouseRepository,
			fx.As(new(repositories.ClickhouseRepository)),
		),
		fx.Annotate(
			postgres.NewExperimentRepository,
			fx.As(new(repositories.ExperimentRepository)),
		),
		fx.Annotate(
			postgres.NewGuardrailRepository,
			fx.As(new(repositories.GuardrailRepository)),
		),
		fx.Annotate(
			postgres.NewMetricRepository,
			fx.As(new(repositories.MetricRepository)),
		),
		fx.Annotate(
			postgres.NewFeatureRepository,
			fx.As(new(repositories.FeatureRepository)),
		),
		fx.Annotate(
			postgres.NewEventRepository,
			fx.As(new(repositories.EventRepository)),
		),
		fx.Annotate(
			postgres.NewUserRepository,
			fx.As(new(repositories.UserRepository)),
		),
		fx.Annotate(
			redis.New,
			fx.As(new(repositories.CacheRepository)),
		),
		fx.Annotate(
			redis.NewAttributionRepository,
			fx.As(new(repositories.AttributionRepository)),
		),
		fx.Annotate(
			redis.NewDeduplicate,
			fx.As(new(repositories.DeduplicateRepository)),
		),
	),
)

var EventServices = fx.Module("services",

	fx.Provide(
		fx.Annotate(
			services.NewUserService,
			fx.As(new(interfaces.UserService)),
		),
		fx.Annotate(
			services.NewEventService,
			fx.As(new(interfaces.EventService)),
		),
		fx.Annotate(
			services.NewAuthService,
			fx.As(new(interfaces.AuthService)),
		),
	),
)

var EventTransport = fx.Module("transport",
	fx.Invoke(
		event.NewRouter,
	),
)

var EventApp = fx.Options(
	fx.Provide(
		kafka.NewEventPublisher,
		kafka.NewEventProcessor,
		kafka.NewClickhouseWriter,
		validate.NewValidate,
		validate.NewConform,
		server.NewEcho,
		middlewares.NewLogger,
		clickhouse.New,
		health.NewChecker,
		postgres.NewPostgresConnection,
		redis.NewRDB,
		redis.New,
		hasher.NewHasher,
	),
	EventRepository,
	EventServices,
	EventTransport,
	fx.Invoke(
		func(*kafka.ClickHouseWriter) {},
		func(*kafka.EventProccessor) {},
	),
)
