package interfaces

import "backend/internal/application/command"

type NotifController interface {
	SendNotification(sendNotificationCommand *command.SendNotificationCommand) error
}
