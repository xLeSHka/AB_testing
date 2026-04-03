package notifications

import (
	"context"
	"fmt"

	"github.com/wneessen/go-mail"

	"backend/internal/domain/entities"
	"backend/internal/infra/logger"
	"backend/internal/infra/metrics"
)

type EmailProvider struct {
	client *mail.Client
	from   string
	logger *logger.Logger
}

func NewEmailProvider(host, username, password, from string, logger *logger.Logger) (*EmailProvider, error) {
	client, err := mail.NewClient(host, mail.WithSMTPAuth(mail.SMTPAuthAutoDiscover), mail.WithTLSPolicy(mail.TLSMandatory),
		mail.WithUsername(username), mail.WithPassword(password))
	if err != nil {
		logger.Errorf("failed to create mail client: %s", err)
		return nil, err
	}
	return &EmailProvider{
		client: client,
		from:   from,
		logger: logger,
	}, nil
}

func (p *EmailProvider) Send(ctx context.Context, notification *entities.Notification) error {
	to := notification.Recipient.Identifier
	msg := mail.NewMsg()
	if err := msg.From(p.from); err != nil {
		metrics.NotificationsErrorsTotal.WithLabelValues(string(notification.Recipient.Type)).Inc()
		p.logger.Errorf("failed to send email: %s", err)
		return &entities.DomainError{
			Message: fmt.Sprintf("unable to send email: %v", err),
			Err:     err,
		}
	}
	if err := msg.To(to); err != nil {
		metrics.NotificationsErrorsTotal.WithLabelValues(string(notification.Recipient.Type)).Inc()
		p.logger.Errorf("failed to send email: %s", err)
		return &entities.DomainError{
			Message: fmt.Sprintf("unable to send email: %v", err),
			Err:     err,
		}
	}
	msg.Subject(notification.Subject)
	msg.SetBodyString(mail.TypeTextPlain, notification.Message)
	err := p.client.DialAndSend(msg)
	if err != nil {
		metrics.NotificationsErrorsTotal.WithLabelValues(string(notification.Recipient.Type)).Inc()
		p.logger.Errorf("failed to send email: %s", err)
		return &entities.DomainError{
			Message: fmt.Sprintf("unable to send email: %v", err),
			Err:     err,
		}
	}
	metrics.NotificationsSentTotal.WithLabelValues(string(notification.Recipient.Type), string(notification.Event)).Inc()
	return nil
}
