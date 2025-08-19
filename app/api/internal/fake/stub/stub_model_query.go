package stub

import (
	"api/internal/core"
	"api/internal/flow/query"
	"context"
)

var _ query.ModelQueryFlow = (*StubModelQuery)(nil)

type StubModelQuery struct{}

func (*StubModelQuery) List(ctx context.Context) ([]*core.Model, error) {
	return []*core.Model{
		{ID: "m1", Name: "model-1"},
	}, nil
}
