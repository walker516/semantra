package core

import "context"

//go:generate mockgen -source=tag_repo.go -destination=../fake/mock/mock_tag_repository.go -package=mock
type TagRepository interface {
	FindByID(ctx context.Context, id string) (*Tag, error)
	Create(ctx context.Context, t *Tag) error
	List(ctx context.Context, label *string) ([]*Tag, error)
}
