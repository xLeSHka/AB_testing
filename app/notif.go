package app

import (
	"go.uber.org/fx"

	"backend/internal/application/interfaces"
	"backend/internal/application/services"
	"backend/internal/domain/repositories"
	"backend/internal/infra/clickhouse"
	"backend/internal/infra/health"
	"backend/internal/infra/notifications"
	"backend/internal/infra/postgres"
	"backend/internal/infra/redis"
	"backend/internal/infra/server"
	"backend/internal/infra/validate"
	"backend/internal/transport/api/handlers/notifaccept"
	"backend/internal/transport/api/middlewares"
)

var NotifRepositories = fx.Module("repositories",
	fx.Provide(
		fx.Annotate(
			postgres.NewNotificationRepository,
			fx.As(new(repositories.NotificationRepository)),
		),
	),
)

var NotifServices = fx.Module("services",
	fx.Provide(
		fx.Annotate(
			services.NewNotificationControllerService,
			fx.As(new(interfaces.NotifController)),
		),
	),
)

var NotifTransport = fx.Module("transport",
	fx.Invoke(
		notifaccept.NewRouter,
	),
)

var NotifApp = fx.Options(
	fx.Provide(
		clickhouse.New,
		redis.NewRDB,
		notifications.NewBotConnection,
		notifications.NewChannelManager,
		validate.NewValidate,
		validate.NewConform,
		server.NewEcho,
		middlewares.NewLogger,
		health.NewChecker,
		postgres.NewPostgresConnection,
	),
	NotifRepositories,
	NotifServices,
	NotifTransport,
)
