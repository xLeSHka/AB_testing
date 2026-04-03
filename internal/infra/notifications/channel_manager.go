package notifications

import (
	"context"

	"go.uber.org/fx"

	"backend/internal/domain/entities"
	"backend/internal/infra/config"
	"backend/internal/infra/logger"
)

type ChannelProvider interface {
	Send(ctx context.Context, notification *entities.Notification) error
}
type ChannelManager struct {
	providers map[entities.NotificationChannel]ChannelProvider
}

func NewChannelManager(config *config.Config, bot *Bot, logger *logger.Logger, lc fx.Lifecycle) (*ChannelManager, error) {
	cm := &ChannelManager{
		providers: make(map[entities.NotificationChannel]ChannelProvider),
	}
	if config.IsControl {

		cm.providers[entities.ChannelTelegram] = NewTelegramProvider(logger, config, bot, lc)
		cm.providers[entities.ChannelSlack] = NewSlackProvider(config.SlackToken, logger)
		emailProvider, err := NewEmailProvider(
			config.SmtpHost,
			config.SmtpUsername,
			config.SmtpPassword,
			config.SmtpFrom,
			logger,
		)
		if err != nil {
			return nil, err
		}

		cm.providers[entities.ChannelEmail] = emailProvider
	}
	return cm, nil
}

func (cm *ChannelManager) GetProvider(channel entities.NotificationChannel) (ChannelProvider, error) {
	provider, ok := cm.providers[channel]
	if !ok {
		return nil, &entities.DomainError{
			Message: "Could not find channel provider",
			Err:     entities.ErrNotFound,
		}
	}
	return provider, nil
}
