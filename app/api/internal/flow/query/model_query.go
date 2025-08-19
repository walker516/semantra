package query

import (
	"api/internal/core"
	"context"
)

type ModelQueryFlow interface {
	List(ctx context.Context) ([]*core.Model, error)
}

type modelQueryFlow struct {
	repo core.ModelRepository
}

func NewModelQuery(r core.ModelRepository) ModelQueryFlow {
	return &modelQueryFlow{repo: r}
}

func (q *modelQueryFlow) List(ctx context.Context) ([]*core.Model, error) {
	return q.repo.List(ctx)
}
