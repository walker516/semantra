package query

import (
	"api/internal/core"
	"context"
)

// FeatureQueryFlow defines the query-side operations.
type FeatureQueryFlow interface {
	List(ctx context.Context, opt core.FeatureListOptions) ([]*core.Feature, error)
	GetByID(ctx context.Context, id string) (*core.Feature, error)
	ListTags(ctx context.Context, featureID string) ([]*core.Tag, error)
}

// featureQueryFlow implements FeatureQueryFlow.
type featureQueryFlow struct {
	repo core.FeatureRepository
}

// NewFeatureQuery returns a new FeatureQueryFlow.
func NewFeatureQuery(r core.FeatureRepository) FeatureQueryFlow {
	return &featureQueryFlow{repo: r}
}

func (q *featureQueryFlow) List(ctx context.Context, opt core.FeatureListOptions) ([]*core.Feature, error) {
	return q.repo.List(ctx, opt)
}

func (u *featureQueryFlow) GetByID(ctx context.Context, id string) (*core.Feature, error) {
	// Optional: validate UUID or do pre-checks here
	return u.repo.FindByID(ctx, id)
}

// ListTags lists tags for a feature.
func (u *featureQueryFlow) ListTags(ctx context.Context, featureID string) ([]*core.Tag, error) {
	return u.repo.ListTags(ctx, featureID)
}
