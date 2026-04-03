package interfaces

import (
	command2 "backend/internal/application/command"
	"backend/internal/application/query"
)

type FeatureService interface {
	CreateFeature(featureCommand *command2.CreateFeatureCommand) (*command2.CreateFeatureCommandResult, error)
	UpdateFeatureDefaultValue(featureCommand *command2.UpdateFeatureDefaultValueCommand) (*command2.UpdateFeatureDefaultValueCommandResult, error)
	GetFeatureByID(featureQuery *query.GetFeatureByIDQuery) (*query.GetFeatureByIDQueryResult, error)
	GetFeatureByKey(featureQuery *query.GetFeatureByKeyQuery) (*query.GetFeatureByKeyQueryResult, error)
	GetAllFeature(query *query.GetAllFeatureQuery) (*query.GetAllFeatureQueryResult, error)
}
