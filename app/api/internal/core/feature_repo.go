package core

import "context"

// FeatureRepository は DB / ES など永続層の抽象
//
//go:generate mockgen -source=feature_repo.go -destination=../fake/mock/mock_feature_repository.go -package=mock
type FeatureRepository interface {
	List(ctx context.Context, opt FeatureListOptions) ([]*Feature, error)
	FindByID(ctx context.Context, id string) (*Feature, error)
	Create(ctx context.Context, f *Feature) error
	Update(ctx context.Context, f *Feature) error
	Delete(ctx context.Context, id string) error

	AddTags(ctx context.Context, featureID string, tagIDs []string) error
	RemoveTags(ctx context.Context, featureID string) error
	ListTags(ctx context.Context, featureID string) ([]*Tag, error)
}
