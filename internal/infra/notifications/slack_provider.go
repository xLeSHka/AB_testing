package notifications

import (
	"context"
	"fmt"

	"github.com/slack-go/slack"

	"backend/internal/domain/entities"
	"backend/internal/infra/logger"
	"backend/internal/infra/metrics"
)

type SlackProvider struct {
	client *slack.Client
	logger *logger.Logger
}

func NewSlackProvider(slackToken string, logger *logger.Logger) *SlackProvider {
	return &SlackProvider{
		client: slack.New(slackToken),
		logger: logger,
	}
}

func (p *SlackProvider) Send(ctx context.Context, notification *entities.Notification) error {
	color := "#36a64f"
	switch notification.Priority {
	case 3:
		color = "#ff0000"
	case 2:
		color = "#ff9900"
	case 1:
		color = "#ffcc00"
	}
	attachment := slack.Attachment{Color: color}

	channelID, timestamp, err := p.client.PostMessage(
		notification.Recipient.Identifier,
		slack.MsgOptionText(notification.Subject, false),
		slack.MsgOptionAttachments(attachment),
		slack.MsgOptionBlocks(
			slack.NewHeaderBlock(
				&slack.TextBlockObject{
					Type: slack.PlainTextType,
					Text: notification.Subject,
				},
			),
			slack.NewSectionBlock(
				&slack.TextBlockObject{
					Type: slack.MarkdownType,
					Text: notification.Subject,
				},
				nil,
				nil,
			),
		),
	)
	if err != nil {
		metrics.NotificationsErrorsTotal.WithLabelValues(string(notification.Recipient.Type)).Inc()
		p.logger.Errorf("Failed to post message to Slack: %v", err)
		return &entities.DomainError{
			Message: fmt.Sprintf("Failed to post message to Slack: %v", err),
			Err:     err,
		}
	}
	metrics.NotificationsSentTotal.WithLabelValues(string(notification.Recipient.Type), string(notification.Event)).Inc()
	p.logger.Infof("Message successfully sent to Slack channel %q at %s", channelID, timestamp)
	return nil
}
