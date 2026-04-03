package interfaces

import (
	"backend/internal/application/command"
	"backend/internal/application/query"
)

type LearningService interface {
	CreateLearning(createCommand *command.CreateLearningCommand) (*command.CreateLearningCommandResult, error)
	GetByExperimentID(getQuery *query.GetLearningByIDQuery) (*query.GetLearningByIDQueryResult, error)
	Update(updateCommand *command.UpdateLearningCommand) (*command.UpdateLearningCommandResult, error)
	FindSimilar(getQuery *query.FindSimilarQuery) (*query.FindSimilarQueryResult, error)
	GetLearningVersions(getQuery *query.GetLearningVersionsQuery) (*query.GetLearningVersionsQueryResult, error)
	GetVersion(getQuery *query.GetLearningVersionQuery) (*query.GetLearningVersionQueryResult, error)
}
