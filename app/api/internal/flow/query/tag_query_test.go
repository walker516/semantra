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

func newMockTagRepo(t *testing.T) *mock.MockTagRepository {
	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)
	return mock.NewMockTagRepository(ctrl)
}

// -----------------------------------------------------------------------------
// List
// -----------------------------------------------------------------------------
func TestTagQuery_List(t *testing.T) {
	t.Parallel()

	testutil.RunFlowCases(t, []testutil.FlowCase[*mock.MockTagRepository]{
		{
			Name: "success",
			SetupMock: func(r *mock.MockTagRepository) {
				r.EXPECT().
					List(gomock.Any(), nil).
					Return([]*core.Tag{{ID: "t1", Name: "tag1"}}, nil)
			},
			Call: func(r *mock.MockTagRepository) (any, error) {
				q := query.NewTagQuery(r)
				return q.List(context.Background(), nil)
			},
			Check: func(t testutil.TestHelperT, got any) {
				require.Len(t, got.([]*core.Tag), 1)
			},
		},
		{
			Name: "repo error",
			SetupMock: func(r *mock.MockTagRepository) {
				r.EXPECT().
					List(gomock.Any(), nil).
					Return(nil, errors.New("db fail"))
			},
			Call: func(r *mock.MockTagRepository) (any, error) {
				q := query.NewTagQuery(r)
				return q.List(context.Background(), nil)
			},
			WantErrStr: "db fail",
		},
	}, newMockTagRepo)
}
