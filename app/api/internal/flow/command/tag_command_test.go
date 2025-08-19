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

func newMockTagRepo(t *testing.T) *mock.MockTagRepository {
	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)
	return mock.NewMockTagRepository(ctrl)
}

func TestTagCommand_Create(t *testing.T) {
	t.Parallel()

	testutil.RunFlowCases(t, []testutil.FlowCase[*mock.MockTagRepository]{
		{
			Name: "success",
			SetupMock: func(r *mock.MockTagRepository) {
				r.EXPECT().
					Create(gomock.Any(), gomock.Any()).
					Return(nil)
			},
			Call: func(r *mock.MockTagRepository) (any, error) {
				uc := command.NewTagCommand(r)
				return uc.Create(context.Background(), &core.Tag{Name: "tag1"})
			},
			Check: func(t testutil.TestHelperT, got any) {
				require.NotEmpty(t, got.(string))
			},
		},
		{
			Name: "repo error",
			SetupMock: func(r *mock.MockTagRepository) {
				r.EXPECT().
					Create(gomock.Any(), gomock.Any()).
					Return(errors.New("create fail"))
			},
			Call: func(r *mock.MockTagRepository) (any, error) {
				uc := command.NewTagCommand(r)
				return uc.Create(context.Background(), &core.Tag{Name: "tag1"})
			},
			WantErrStr: "create fail",
		},
	}, newMockTagRepo)
}
