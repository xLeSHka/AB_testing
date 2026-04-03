package interfaces

import (
	"backend/internal/application/command"
	"backend/internal/application/query"
)

type GuardrailService interface {
	CreateGuardrail(createCommand *command.CreateGuardrailCommand) (*command.CreateGuardrailCommandResult, error)
	GetGuardrailByID(getGuardrailByIDQuery *query.GetGuardrailByIDQuery) (*query.GetGuardrailByIDQueryResult, error)
	GetAllGuardrails(getAllGuardrailsQuery *query.GetAllGuardrailsQuery) (*query.GetAllGuardrailsQueryResult, error)
	UpdateGuardrail(updateCommand *command.UpdateGuardrailCommand) (*command.UpdateGuardrailCommandResult, error)
	DeleteGuardrail(deleteCommand *command.DeleteGuardrailCommand) error
	GetGuardrailIncidents(getGuardrailIncidents *query.GetGuardrailIncidentsQuery) (*query.GetGuardrailIncidentsQueryResult, error)
}
