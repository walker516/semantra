package repo

import (
	"api/internal/core"
	"api/internal/repo/postgres"
	"path/filepath"

	"github.com/jmoiron/sqlx"
)

type Repositories struct {
	Feature core.FeatureRepository
	Tag     core.TagRepository
	Model   core.ModelRepository
}

func NewRepositories(pg *sqlx.DB) *Repositories {
	featureTmpl := filepath.Join("templates", "sql", "feature", "queries.sql")
	tagTmpl := filepath.Join("templates", "sql", "tag", "queries.sql")
	modelTmpl := filepath.Join("templates", "sql", "model", "queries.sql")

	return &Repositories{
		Feature: postgres.NewFeatureRepository(pg, featureTmpl),
		Tag:     postgres.NewTagRepository(pg, tagTmpl),
		Model:   postgres.NewModelRepository(pg, modelTmpl),
	}
}
