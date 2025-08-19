package query

import (
	"api/internal/core"
	"context"
)

type TagQueryFlow interface {
	List(ctx context.Context, label *string) ([]*core.Tag, error)
}

type tagQueryFlow struct {
	repo core.TagRepository
}

func NewTagQuery(r core.TagRepository) TagQueryFlow {
	return &tagQueryFlow{repo: r}
}

func (q *tagQueryFlow) List(ctx context.Context, label *string) ([]*core.Tag, error) {
	return q.repo.List(ctx, label)
}
