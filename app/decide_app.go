package app

import (
	"go.uber.org/fx"

	"backend/internal/application/interfaces"
	"backend/internal/application/services"
	"backend/internal/domain/repositories"
	"backend/internal/infra/autoramp"
	"backend/internal/infra/clickhouse"
	"backend/internal/infra/guardrail"
	"backend/internal/infra/health"
	"backend/internal/infra/kafka"
	"backend/internal/infra/postgres"
	"backend/internal/infra/redis"
	"backend/internal/infra/server"
	"backend/internal/infra/validate"
	"backend/internal/transport/api/handlers/experiment"
	"backend/internal/transport/api/middlewares"
	"backend/pkg/hasher"
)

var DecideRepository = fx.Module("repositories",
	fx.Provide(
		fx.Annotate(
			postgres.NewFeatureRepository,
			fx.As(new(repositories.FeatureRepository)),
		),
		fx.Annotate(
			postgres.NewExperimentRepository,
			fx.As(new(repositories.ExperimentRepository)),
		),
		fx.Annotate(
			postgres.NewApprovalGroupRepository,
			fx.As(new(repositories.ApprovalGroupRepository)),
		),
		fx.Annotate(
			postgres.NewUserRepository,
			fx.As(new(repositories.UserRepository)),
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
			redis.New,
			fx.As(new(repositories.CacheRepository)),
		),
		fx.Annotate(
			postgres.NewLearningRepository,
			fx.As(new(repositories.LearningRepository)),
		),
		fx.Annotate(
			postgres.NewEventRepository,
			fx.As(new(repositories.EventRepository)),
		),
		fx.Annotate(
			postgres.NewNotificationRepository,
			fx.As(new(repositories.NotificationRepository)),
		),
	),
)

var DecideServices = fx.Module("services",

	fx.Provide(
		fx.Annotate(
			services.NewUserService,
			fx.As(new(interfaces.UserService)),
		),
		fx.Annotate(
			services.NewLearningService,
			fx.As(new(interfaces.LearningService)),
		),
		fx.Annotate(
			services.NewExperimentService,
			fx.As(new(interfaces.ExperimentService)),
		),
		fx.Annotate(
			services.NewApprovalGroupService,
			fx.As(new(interfaces.ApprovalGroupService)),
		),
		fx.Annotate(
			services.NewAuthService,
			fx.As(new(interfaces.AuthService)),
		),
		fx.Annotate(
			services.NewNotificationService,
			fx.As(new(interfaces.NotificationService)),
		),
	),
)

var DecideTransport = fx.Module("transport",
	fx.Invoke(
		experiment.NewRouter,
	),
)

var DecideApp = fx.Options(
	fx.Provide(
		autoramp.NewRampWorker,
		guardrail.NewGuardrailWorker,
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

	DecideRepository,
	DecideServices,
	DecideTransport,
)
