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

func newMockModelRepo(t *testing.T) *mock.MockModelRepository {
	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)
	return mock.NewMockModelRepository(ctrl)
}

// -----------------------------------------------------------------------------
// List
// -----------------------------------------------------------------------------
func TestModelQuery_List(t *testing.T) {
	t.Parallel()

	testutil.RunFlowCases(t, []testutil.FlowCase[*mock.MockModelRepository]{
		{
			Name: "success",
			SetupMock: func(r *mock.MockModelRepository) {
				r.EXPECT().
					List(gomock.Any()).
					Return([]*core.Model{{ID: "m1", Name: "model-1"}}, nil)
			},
			Call: func(r *mock.MockModelRepository) (any, error) {
				q := query.NewModelQuery(r)
				return q.List(context.Background())
			},
			Check: func(t testutil.TestHelperT, got any) {
				require.Len(t, got.([]*core.Model), 1)
			},
		},
		{
			Name: "repo error",
			SetupMock: func(r *mock.MockModelRepository) {
				r.EXPECT().
					List(gomock.Any()).
					Return(nil, errors.New("db fail"))
			},
			Call: func(r *mock.MockModelRepository) (any, error) {
				q := query.NewModelQuery(r)
				return q.List(context.Background())
			},
			WantErrStr: "db fail",
		},
	}, newMockModelRepo)
}
