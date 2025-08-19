package stub

import (
	"api/internal/core"
	"api/internal/flow/command"
	"context"
)

var _ command.FeatureCommandFlow = (*StubCommand)(nil)

type StubCommand struct{}

func (*StubCommand) Create(ctx context.Context, f *core.Feature) (string, error) {
	return "mock-id", nil
}
func (*StubCommand) Update(ctx context.Context, f *core.Feature) error {
	return nil
}
func (*StubCommand) Delete(ctx context.Context, id string) error {
	return nil
}

func (*StubCommand) AddTags(ctx context.Context, featureID string, tagIDs []string) error {
	return nil
}

func (*StubCommand) RemoveTags(ctx context.Context, featureID string) error {
	return nil
}
