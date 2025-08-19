package ctrl_test

import (
	"api/internal/ctrl"
	"api/internal/fake/stub"
	"api/internal/mw/auth"
	"api/pkg/testutil"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestModelCtrl_List(t *testing.T) {
	t.Parallel()

	h := ctrl.NewModelCtrl(&stub.StubModelQuery{})

	cases := []testutil.EchoHandlerCase{
		{
			Name:          "success",
			Method:        http.MethodGet,
			Path:          "/models",
			QueryParams:   map[string]string{"usr_id": "test-user"},
			Handler:       h.List,
			UseMiddleware: true,
			WantStatus:    http.StatusOK,
			WantBodyFunc: func(t testutil.TestHelperT, body []byte) {
				var resp []map[string]any
				_ = json.Unmarshal(body, &resp)
				assert.Equal(t, "model-1", resp[0]["name"])
			},
		},
	}

	testutil.RunEchoHandlerTests(t, cases, auth.RequireUserID())
}
