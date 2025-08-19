package core

import "context"

//go:generate mockgen -source=model_repo.go -destination=../fake/mock/mock_model_repository.go -package=mock
type ModelRepository interface {
	FindByID(ctx context.Context, id string) (*Model, error)
	List(ctx context.Context) ([]*Model, error)
}
