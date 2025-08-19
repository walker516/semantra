package flow

import (
	"api/internal/flow/command"
	"api/internal/flow/query"
	"api/internal/repo"
)

type Flows struct {
	FeatureCmd command.FeatureCommandFlow
	TagCmd     command.TagCommandFlow

	Feature query.FeatureQueryFlow
	Model   query.ModelQueryFlow
	Tag     query.TagQueryFlow
}

func NewFlows(r *repo.Repositories) *Flows {
	return &Flows{
		FeatureCmd: command.NewFeatureCommand(r.Feature),
		TagCmd:     command.NewTagCommand(r.Tag),

		Feature: query.NewFeatureQuery(r.Feature),
		Model:   query.NewModelQuery(r.Model),
		Tag:     query.NewTagQuery(r.Tag),
	}
}
