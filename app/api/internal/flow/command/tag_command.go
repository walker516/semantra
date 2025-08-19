package command

import (
	"api/internal/core"
	"context"

	"github.com/google/uuid"
)

type TagCommandFlow interface {
	Create(ctx context.Context, t *core.Tag) (string, error)
}

type tagCommandFlow struct {
	repo core.TagRepository
}

func NewTagCommand(r core.TagRepository) TagCommandFlow {
	return &tagCommandFlow{repo: r}
}

func (u *tagCommandFlow) Create(ctx context.Context, t *core.Tag) (string, error) {
	if t.ID == "" {
		t.ID = uuid.NewString()
	}
	return t.ID, u.repo.Create(ctx, t)
}
