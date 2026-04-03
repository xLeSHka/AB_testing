package notifications

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"go.uber.org/fx"

	"backend/internal/domain/entities"
	"backend/internal/infra/config"
	"backend/internal/infra/logger"
	"backend/internal/infra/metrics"
)

type TelegramProvider struct {
	bot       *Bot
	logger    *logger.Logger
	isControl bool
}

type Bot struct {
	Api       *tgbotapi.BotAPI
	logger    *logger.Logger
	isControl bool
}

func NewBotConnection(cfg *config.Config, logger *logger.Logger) (*Bot, error) {
	var botAPI *tgbotapi.BotAPI
	var err error
	if cfg.IsControl {
		botAPI, err = tgbotapi.NewBotAPI(cfg.TelegramBotToken)
		if err != nil {
			return nil, err
		}
	}
	return &Bot{
		Api:       botAPI,
		logger:    logger,
		isControl: cfg.IsControl,
	}, nil
}

func (b *Bot) Run(ctx context.Context) error {
	if b.isControl {
		u := tgbotapi.NewUpdate(0)
		updates := b.Api.GetUpdatesChan(u)
		for update := range updates {
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Ваш Chad ID: `%d`", update.Message.Chat.ID))
				msg.ParseMode = tgbotapi.ModeMarkdownV2
				_, err := b.Api.Send(msg)
				if err != nil {
					metrics.NotificationsErrorsTotal.WithLabelValues("telegram").Inc()
					b.logger.Warnf("Error sending message: %v", err)
				}
				metrics.NotificationsSentTotal.WithLabelValues("telegram", "get.chat.id").Inc()
			}
		}
	}
	return nil
}

func NewTelegramProvider(logger *logger.Logger, cfg *config.Config, bot *Bot, lc fx.Lifecycle) *TelegramProvider {
	ctxWithCancel, cancel := context.WithCancel(context.Background())
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if cfg.IsControl && !cfg.IsTest {
				go func() {
					err := bot.Run(ctxWithCancel)
					if err != nil {
						logger.Warnf("Error sending message: %v", err)
						return
					}
				}()
				logger.Infof("telegram bot polling")
			} else {
				logger.Infof("bot polling disabled (test mode or not control)")
			}
			return nil
		},
		OnStop: func(ctx context.Context) error {
			cancel()
			return nil
		},
	})
	return &TelegramProvider{
		bot:       bot,
		logger:    logger,
		isControl: cfg.IsControl,
	}
}

func escapeMarkdownV2(text string) string {
	replacer := strings.NewReplacer(
		`_`, `\_`,
		`*`, `\*`,
		`[`, `\[`,
		`]`, `\]`,
		`(`, `\(`,
		`)`, `\)`,
		`~`, `\~`,
		"`", "\\`",
		`>`, `\>`,
		`#`, `\#`,
		`+`, `\+`,
		`-`, `\-`,
		`=`, `\=`,
		`|`, `\|`,
		`{`, `\{`,
		`}`, `\}`,
		`.`, `\.`,
		`!`, `\!`,
	)
	return replacer.Replace(text)
}

func (p *TelegramProvider) Send(ctx context.Context, notification *entities.Notification) error {
	if !p.isControl {
		return nil
	}
	chatID := notification.Recipient.Identifier
	text := fmt.Sprintf("*%s*\n\n%s", escapeMarkdownV2(notification.Subject), escapeMarkdownV2(notification.Message))
	chID, err := strconv.ParseInt(chatID, 10, 64)
	if err != nil {
		metrics.NotificationsErrorsTotal.WithLabelValues(string(notification.Recipient.Type)).Inc()
		p.logger.Warnf("failed to parse chat id: %v", err)
		return &entities.DomainError{
			Message: "failed to parse chat id",
			Err:     err,
		}
	}
	msg := tgbotapi.NewMessage(chID, text)
	msg.ParseMode = tgbotapi.ModeMarkdownV2
	_, err = p.bot.Api.Send(msg)
	if err != nil {
		metrics.NotificationsErrorsTotal.WithLabelValues(string(notification.Recipient.Type)).Inc()
		p.logger.Warnf("Error sending message: %v", err)
		return &entities.DomainError{
			Message: fmt.Sprintf("Error sending message: %v", err),
			Err:     err,
		}
	}
	metrics.NotificationsSentTotal.WithLabelValues(string(notification.Recipient.Type), string(notification.Event)).Inc()
	return nil
}
