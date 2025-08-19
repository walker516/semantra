package stub

import (
	"api/internal/core"
	"api/internal/flow/command"
	"context"
)

var _ command.TagCommandFlow = (*StubTagCommand)(nil)

type StubTagCommand struct{}

func (*StubTagCommand) Create(ctx context.Context, t *core.Tag) (string, error) {
	return "mock-tag-id", nil
}
