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

// TagCtrl_Create
func TestTagCtrl_Create(t *testing.T) {
	t.Parallel()

	h := ctrl.NewTagCtrl(&stub.StubTagCommand{}, &stub.StubTagQuery{})

	cases := []testutil.EchoHandlerCase{
		{
			Name:          "success",
			Method:        http.MethodPost,
			Path:          "/tags",
			Body:          []byte(`{"name":"TagOne"}`),
			QueryParams:   map[string]string{"usr_id": "test-user"},
			Handler:       h.Create,
			UseMiddleware: true,
			WantStatus:    http.StatusCreated,
			WantBodyFunc: func(t testutil.TestHelperT, body []byte) {
				var resp map[string]any
				_ = json.Unmarshal(body, &resp)
				assert.Equal(t, "mock-tag-id", resp["id"])
			},
		},
		{
			Name:          "missing name",
			Method:        http.MethodPost,
			Path:          "/tags",
			Body:          []byte(`{}`),
			QueryParams:   map[string]string{"usr_id": "test-user"},
			Handler:       h.Create,
			UseMiddleware: true,
			WantStatus:    http.StatusBadRequest,
		},
	}

	testutil.RunEchoHandlerTests(t, cases, auth.RequireUserID())
}

// TagCtrl_List
func TestTagCtrl_List(t *testing.T) {
	t.Parallel()

	h := ctrl.NewTagCtrl(&stub.StubTagCommand{}, &stub.StubTagQuery{})

	cases := []testutil.EchoHandlerCase{
		{
			Name:          "success",
			Method:        http.MethodGet,
			Path:          "/tags",
			QueryParams:   map[string]string{"usr_id": "test-user"},
			Handler:       h.List,
			UseMiddleware: true,
			WantStatus:    http.StatusOK,
			WantBodyFunc: func(t testutil.TestHelperT, body []byte) {
				var resp []map[string]any
				_ = json.Unmarshal(body, &resp)
				assert.Equal(t, "TagOne", resp[0]["name"])
			},
		},
	}

	testutil.RunEchoHandlerTests(t, cases, auth.RequireUserID())
}
