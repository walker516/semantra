package command_test

import (
	"api/internal/core"
	"api/internal/fake/mock"
	"api/internal/flow/command"
	"api/pkg/testutil"
	"context"
	"errors"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

// -----------------------------------------------------------------------------
// helper: new mock repository
// -----------------------------------------------------------------------------
func newMockFeatureRepo(t *testing.T) *mock.MockFeatureRepository {
	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)
	return mock.NewMockFeatureRepository(ctrl)
}

// -----------------------------------------------------------------------------
// Create
// -----------------------------------------------------------------------------
func TestFeatureCommand_Create(t *testing.T) {
	t.Parallel()

	testutil.RunFlowCases(t, []testutil.FlowCase[*mock.MockFeatureRepository]{
		{
			Name: "success",
			SetupMock: func(r *mock.MockFeatureRepository) {
				r.EXPECT().
					Create(gomock.Any(), gomock.Any()).
					Return(nil)
			},
			Call: func(r *mock.MockFeatureRepository) (any, error) {
				uc := command.NewFeatureCommand(r)
				return uc.Create(context.Background(), &core.Feature{ID: "abc"})
			},
			Check: func(t testutil.TestHelperT, got any) {
				require.Equal(t, "abc", got.(string))
			},
		},
		{
			Name: "repo error",
			SetupMock: func(r *mock.MockFeatureRepository) {
				r.EXPECT().
					Create(gomock.Any(), gomock.Any()).
					Return(errors.New("db fail"))
			},
			Call: func(r *mock.MockFeatureRepository) (any, error) {
				uc := command.NewFeatureCommand(r)
				return uc.Create(context.Background(), &core.Feature{ID: "abc"})
			},
			WantErrStr: "db fail",
		},
	}, newMockFeatureRepo)
}

// -----------------------------------------------------------------------------
// Update
// -----------------------------------------------------------------------------
func TestFeatureCommand_Update(t *testing.T) {
	t.Parallel()

	testutil.RunFlowCases(t, []testutil.FlowCase[*mock.MockFeatureRepository]{
		{
			Name: "success",
			SetupMock: func(r *mock.MockFeatureRepository) {
				r.EXPECT().Update(gomock.Any(), gomock.Any()).Return(nil)
			},
			Call: func(r *mock.MockFeatureRepository) (any, error) {
				uc := command.NewFeatureCommand(r)
				return nil, uc.Update(context.Background(), &core.Feature{})
			},
		},
		{
			Name: "repo error",
			SetupMock: func(r *mock.MockFeatureRepository) {
				r.EXPECT().Update(gomock.Any(), gomock.Any()).
					Return(errors.New("update fail"))
			},
			Call: func(r *mock.MockFeatureRepository) (any, error) {
				uc := command.NewFeatureCommand(r)
				return nil, uc.Update(context.Background(), &core.Feature{})
			},
			WantErrStr: "update fail",
		},
	}, newMockFeatureRepo)
}

// -----------------------------------------------------------------------------
// Delete
// -----------------------------------------------------------------------------
func TestFeatureCommand_Delete(t *testing.T) {
	t.Parallel()

	testutil.RunFlowCases(t, []testutil.FlowCase[*mock.MockFeatureRepository]{
		{
			Name: "success",
			SetupMock: func(r *mock.MockFeatureRepository) {
				r.EXPECT().Delete(gomock.Any(), "abc").Return(nil)
			},
			Call: func(r *mock.MockFeatureRepository) (any, error) {
				uc := command.NewFeatureCommand(r)
				return nil, uc.Delete(context.Background(), "abc")
			},
		},
		{
			Name: "repo error",
			SetupMock: func(r *mock.MockFeatureRepository) {
				r.EXPECT().Delete(gomock.Any(), "abc").
					Return(errors.New("delete fail"))
			},
			Call: func(r *mock.MockFeatureRepository) (any, error) {
				uc := command.NewFeatureCommand(r)
				return nil, uc.Delete(context.Background(), "abc")
			},
			WantErrStr: "delete fail",
		},
	}, newMockFeatureRepo)
}

// -----------------------------------------------------------------------------
// AddTags
// -----------------------------------------------------------------------------
func TestFeatureCommand_AddTags(t *testing.T) {
	t.Parallel()

	testutil.RunFlowCases(t, []testutil.FlowCase[*mock.MockFeatureRepository]{
		{
			Name: "success",
			SetupMock: func(r *mock.MockFeatureRepository) {
				r.EXPECT().AddTags(gomock.Any(), "abc", []string{"tag-1", "tag-2"}).Return(nil)
			},
			Call: func(r *mock.MockFeatureRepository) (any, error) {
				uc := command.NewFeatureCommand(r)
				return nil, uc.AddTags(context.Background(), "abc", []string{"tag-1", "tag-2"})
			},
		},
		{
			Name: "repo error",
			SetupMock: func(r *mock.MockFeatureRepository) {
				r.EXPECT().AddTags(gomock.Any(), "abc", []string{"tag-1"}).
					Return(errors.New("add fail"))
			},
			Call: func(r *mock.MockFeatureRepository) (any, error) {
				uc := command.NewFeatureCommand(r)
				return nil, uc.AddTags(context.Background(), "abc", []string{"tag-1"})
			},
			WantErrStr: "add fail",
		},
	}, newMockFeatureRepo)
}

// -----------------------------------------------------------------------------
// RemoveTags
// -----------------------------------------------------------------------------
func TestFeatureCommand_RemoveTags(t *testing.T) {
	t.Parallel()

	testutil.RunFlowCases(t, []testutil.FlowCase[*mock.MockFeatureRepository]{
		{
			Name: "success",
			SetupMock: func(r *mock.MockFeatureRepository) {
				r.EXPECT().RemoveTags(gomock.Any(), "abc").Return(nil)
			},
			Call: func(r *mock.MockFeatureRepository) (any, error) {
				uc := command.NewFeatureCommand(r)
				return nil, uc.RemoveTags(context.Background(), "abc")
			},
		},
		{
			Name: "repo error",
			SetupMock: func(r *mock.MockFeatureRepository) {
				r.EXPECT().RemoveTags(gomock.Any(), "abc").
					Return(errors.New("remove fail"))
			},
			Call: func(r *mock.MockFeatureRepository) (any, error) {
				uc := command.NewFeatureCommand(r)
				return nil, uc.RemoveTags(context.Background(), "abc")
			},
			WantErrStr: "remove fail",
		},
	}, newMockFeatureRepo)
}
