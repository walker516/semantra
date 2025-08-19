package command

import (
	"api/internal/core"
	"context"
	"fmt"

	"github.com/google/uuid"
)

// FeatureCommandFlow defines the command-side operations.
type FeatureCommandFlow interface {
	Create(ctx context.Context, f *core.Feature) (string, error)
	Update(ctx context.Context, f *core.Feature) error
	Delete(ctx context.Context, id string) error
	AddTags(ctx context.Context, featureID string, tagIDs []string) error
	RemoveTags(ctx context.Context, featureID string) error
}

// featureCommandFlow implements FeatureCommandFlow.
type featureCommandFlow struct {
	repo core.FeatureRepository
}

// NewFeatureCommand returns a new FeatureCommandFlow.
func NewFeatureCommand(r core.FeatureRepository) FeatureCommandFlow {
	return &featureCommandFlow{repo: r}
}

func (u *featureCommandFlow) Create(ctx context.Context, f *core.Feature) (string, error) {
	if f.ID == "" {
		f.ID = uuid.NewString()
	}
	return f.ID, u.repo.Create(ctx, f)
}

func (u *featureCommandFlow) Update(ctx context.Context, f *core.Feature) error {
	return u.repo.Update(ctx, f)
}

func (u *featureCommandFlow) Delete(ctx context.Context, id string) error {
	return u.repo.Delete(ctx, id)
}

// AddTags adds tags to a feature.
func (u *featureCommandFlow) AddTags(ctx context.Context, featureID string, tagIDs []string) error {
	if featureID == "" || len(tagIDs) == 0 {
		return fmt.Errorf("invalid input")
	}
	return u.repo.AddTags(ctx, featureID, tagIDs)
}

// RemoveTags removes tags from a feature.
func (u *featureCommandFlow) RemoveTags(ctx context.Context, featureID string) error {
	if featureID == "" {
		return fmt.Errorf("invalid feature ID")
	}
	return u.repo.RemoveTags(ctx, featureID)
}
