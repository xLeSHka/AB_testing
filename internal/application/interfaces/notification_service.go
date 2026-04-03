package interfaces

import (
	"backend/internal/application/command"
	"backend/internal/application/query"
)

type NotificationService interface {
	CreateRule(createRuleCommand *command.CreateRuleCommand) (*command.CreateRuleCommandResult, error)
	GetRule(getRuleQuery *query.GetRuleByIDQuery) (*query.GetRuleByIDQueryResult, error)
	GetAllRules(getAllRulesQuery *query.GetAllRulesQuery) (*query.GetAllRulesQueryResult, error)
	UpdateRule(updateNotification *command.UpdateNotificationRuleCommand) (*command.UpdateNotificationRuleCommandResult, error)
	DeleteRule(deleteNotificationCommand *command.DeleteNotificationRuleCommand) error
	SendNotification(sendNotificationCommand *command.SendNotificationCommand) error
}
