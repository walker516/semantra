package stub

import (
	"api/internal/core"
	"api/internal/flow/query"
	"context"
)

var _ query.FeatureQueryFlow = (*StubQuery)(nil)

type StubQuery struct{}

func (m *StubQuery) List(ctx context.Context, opt core.FeatureListOptions) ([]*core.Feature, error) {
	modelID := ""
	if opt.ModelID != nil {
		modelID = *opt.ModelID
	}
	return []*core.Feature{
		{
			ID:      "feat-123",
			ModelID: modelID,
			Geom:    "{}",
		},
	}, nil
}

func (m *StubQuery) GetByID(ctx context.Context, id string) (*core.Feature, error) {
	return &core.Feature{
		ID:      id,
		ModelID: "model-123",
		Geom:    "{}",
	}, nil
}

func (m *StubQuery) ListTags(ctx context.Context, featureID string) ([]*core.Tag, error) {
	return []*core.Tag{
		{ID: "tag-1", Name: "Tag One"},
		{ID: "tag-2", Name: "Tag Two"},
	}, nil
}
