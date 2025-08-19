package stub

import (
	"api/internal/core"
	"api/internal/flow/query"
	"context"
)

var _ query.TagQueryFlow = (*StubTagQuery)(nil)

type StubTagQuery struct{}

func (*StubTagQuery) List(ctx context.Context, modelID *string) ([]*core.Tag, error) {
	return []*core.Tag{
		{ID: "t1", Name: "TagOne"},
	}, nil
}
