package query_test

import (
	"api/internal/core"
	"api/internal/fake/mock"
	"api/internal/flow/query"
	"api/pkg/testutil"
	"context"
	"errors"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

func newMockFeatureRepo(t *testing.T) *mock.MockFeatureRepository {
	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)
	return mock.NewMockFeatureRepository(ctrl)
}

// -----------------------------------------------------------------------------
// List
// -----------------------------------------------------------------------------
func TestFeatureQuery_List(t *testing.T) {
	t.Parallel()

	testutil.RunFlowCases(t, []testutil.FlowCase[*mock.MockFeatureRepository]{
		{
			Name: "success",
			SetupMock: func(r *mock.MockFeatureRepository) {
				r.EXPECT().
					List(gomock.Any(), gomock.Any()).
					Return([]*core.Feature{
						{ID: "feat-1", ModelID: "model-123"},
						{ID: "feat-2", ModelID: "model-123"},
					}, nil)
			},
			Call: func(r *mock.MockFeatureRepository) (any, error) {
	q := query.NewFeatureQuery(r)
	bbox := [4]float64{139.0, 35.0, 140.0, 36.0}
	modelID := "model-123"
	return q.List(context.Background(), core.FeatureListOptions{
		BBox:    &bbox,
		ModelID: &modelID,
	})
},

			Check: func(t testutil.TestHelperT, got any) {
				feats := got.([]*core.Feature)
				require.Len(t, feats, 2)
				require.Equal(t, "feat-1", feats[0].ID)
				require.Equal(t, "model-123", feats[0].ModelID)
			},
		},
		{
			Name: "repo error",
			SetupMock: func(r *mock.MockFeatureRepository) {
				r.EXPECT().
					List(gomock.Any(), gomock.Any()).
					Return(nil, errors.New("db fail"))
			},
			Call: func(r *mock.MockFeatureRepository) (any, error) {
				q := query.NewFeatureQuery(r)
				return q.List(context.Background(), core.FeatureListOptions{})
			},
			WantErrStr: "db fail",
		},
	}, newMockFeatureRepo)
}

// -----------------------------------------------------------------------------
// GetByID
// -----------------------------------------------------------------------------
func TestFeatureQuery_GetByID(t *testing.T) {
	t.Parallel()

	testutil.RunFlowCases(t, []testutil.FlowCase[*mock.MockFeatureRepository]{
		{
			Name: "success",
			SetupMock: func(r *mock.MockFeatureRepository) {
				r.EXPECT().
					FindByID(gomock.Any(), "abc").
					Return(&core.Feature{ID: "abc"}, nil)
			},
			Call: func(r *mock.MockFeatureRepository) (any, error) {
				q := query.NewFeatureQuery(r)
				return q.GetByID(context.Background(), "abc")
			},
			Check: func(t testutil.TestHelperT, got any) {
				require.Equal(t, "abc", got.(*core.Feature).ID)
			},
		},
		{
			Name: "repo error",
			SetupMock: func(r *mock.MockFeatureRepository) {
				r.EXPECT().
					FindByID(gomock.Any(), "abc").
					Return(nil, errors.New("not found"))
			},
			Call: func(r *mock.MockFeatureRepository) (any, error) {
				q := query.NewFeatureQuery(r)
				return q.GetByID(context.Background(), "abc")
			},
			WantErrStr: "not found",
		},
	}, newMockFeatureRepo)
}

// -----------------------------------------------------------------------------
// ListTags
// -----------------------------------------------------------------------------
func TestFeatureQuery_ListTags(t *testing.T) {
	t.Parallel()

	testutil.RunFlowCases(t, []testutil.FlowCase[*mock.MockFeatureRepository]{
		{
			Name: "success",
			SetupMock: func(r *mock.MockFeatureRepository) {
				r.EXPECT().ListTags(gomock.Any(), "abc").
					Return([]*core.Tag{
						{ID: "tag-1", Name: "Tag One"},
						{ID: "tag-2", Name: "Tag Two"},
					}, nil)
			},
			Call: func(r *mock.MockFeatureRepository) (any, error) {
				q := query.NewFeatureQuery(r)
				return q.ListTags(context.Background(), "abc")
			},
			Check: func(t testutil.TestHelperT, got any) {
				tags := got.([]*core.Tag)
				require.Len(t, tags, 2)
				require.Equal(t, "tag-1", tags[0].ID)
			},
		},
		{
			Name: "repo error",
			SetupMock: func(r *mock.MockFeatureRepository) {
				r.EXPECT().ListTags(gomock.Any(), "abc").
					Return(nil, errors.New("not found"))
			},
			Call: func(r *mock.MockFeatureRepository) (any, error) {
				q := query.NewFeatureQuery(r)
				return q.ListTags(context.Background(), "abc")
			},
			WantErrStr: "not found",
		},
	}, newMockFeatureRepo)
}
