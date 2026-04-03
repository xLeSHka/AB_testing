package interfaces

import (
	"backend/internal/application/command"
	"backend/internal/application/query"
)

type UserService interface {
	CreateUser(userCommand *command.CreateUserCommand) (*command.CreateUserCommandResult, error)
	UpdateUser(userCommand *command.UpdateUserCommand) (*command.UpdateUserCommandResult, error)
	UpdateUserRole(updateUserCommand *command.UpdateUserRoleCommand) (*command.UpdateUserCommandResult, error)
	GetUserByID(userQuery *query.GetUserByIDQuery) (*query.GetUserByIDQueryResult, error)
	GetAllUser(query *query.GetAllUserQuery) (*query.GetAllUserQueryResult, error)
	GetUserByEmail(userQuery *query.GetUserByEmailQuery) (*query.GetUserByEmailQueryResult, error)
}
