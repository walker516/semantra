package ctrl_test

import (
	"api/internal/ctrl"
	"api/internal/fake/stub"
	"api/internal/mw/auth"
	"api/pkg/testutil"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// --------------------------------------------------------------
// List
// --------------------------------------------------------------

func TestFeatureCtrl_List(t *testing.T) {
	t.Parallel()

	h := ctrl.NewFeatureCtrl(&stub.StubCommand{}, &stub.StubQuery{})

	cases := []testutil.EchoHandlerCase{
		{
			Name:   "success with bbox and model_id",
			Method: http.MethodGet,
			Path:   "/features",
			QueryParams: map[string]string{
				"bbox":     "139.0,35.0,140.0,36.0",
				"model_id": "model-123",
				"usr_id":   "test-user",
			},
			Handler:       h.List,
			UseMiddleware: true,
			WantStatus:    http.StatusOK,
			WantBodyFunc: func(t testutil.TestHelperT, body []byte) {
				var feats []map[string]any
				_ = json.Unmarshal(body, &feats)
				assert.GreaterOrEqual(t, len(feats), 1)
				assert.Equal(t, "model-123", feats[0]["model_id"])
			},
		},
		{
			Name:   "bad bbox param",
			Method: http.MethodGet,
			Path:   "/features",
			QueryParams: map[string]string{
				"bbox":   "invalid,bbox,param",
				"usr_id": "test-user",
			},
			Handler:       h.List,
			UseMiddleware: true,
			WantStatus:    http.StatusBadRequest,
		},
	}

	testutil.RunEchoHandlerTests(t, cases, auth.RequireUserID())
}

// --------------------------------------------------------------
// GetByID
// --------------------------------------------------------------

func TestFeatureCtrl_GetByID(t *testing.T) {
	t.Parallel()

	mockQry := &stub.StubQuery{} // gomock に置き換えてもOK
	h := ctrl.NewFeatureCtrl(&stub.StubCommand{}, mockQry)

	cases := []testutil.EchoHandlerCase{
		{
			Name:          "success",
			Method:        http.MethodGet,
			Path:          "/features/:id",
			ParamNames:    []string{"id"},
			ParamValues:   []string{uuid.NewString()},
			QueryParams:   map[string]string{"usr_id": "test-user"},
			Handler:       h.GetByID,
			UseMiddleware: true,
			SetupMock: func() {
				// stub.MockQry は success固定
			},
			WantStatus: http.StatusOK,
			WantBodyFunc: func(t testutil.TestHelperT, body []byte) {
				var resp map[string]any
				_ = json.Unmarshal(body, &resp)
				assert.Equal(t, "model-123", resp["model_id"])
			},
		},
		{
			Name:          "invalid UUID",
			Method:        http.MethodGet,
			Path:          "/features/:id",
			ParamNames:    []string{"id"},
			ParamValues:   []string{"bad-id"},
			QueryParams:   map[string]string{"usr_id": "test-user"},
			Handler:       h.GetByID,
			UseMiddleware: true,
			WantStatus:    http.StatusBadRequest,
		},
		{
			Name:          "missing_usr_id",
			Method:        http.MethodGet,
			Path:          "/features/:id",
			ParamNames:    []string{"id"},
			ParamValues:   []string{uuid.NewString()},
			Handler:       h.GetByID,
			UseMiddleware: true,
			WantStatus:    http.StatusUnauthorized,
		},
	}

	testutil.RunEchoHandlerTests(t, cases, auth.RequireUserID())
}

// --------------------------------------------------------------
// Create
// --------------------------------------------------------------

func TestFeatureCtrl_Create(t *testing.T) {
	t.Parallel()

	h := ctrl.NewFeatureCtrl(&stub.StubCommand{}, &stub.StubQuery{})

	cases := []testutil.EchoHandlerCase{
		{
			Name:   "success",
			Method: http.MethodPost,
			Path:   "/features",
			Body: []byte(`{
				"model_id": "model-123",
				"geom": "{}"
			}`),
			QueryParams:   map[string]string{"usr_id": "test-user"},
			Handler:       h.Create,
			UseMiddleware: true,
			WantStatus:    http.StatusCreated,
			WantBodyFunc: func(t testutil.TestHelperT, body []byte) {
				var resp map[string]any
				_ = json.Unmarshal(body, &resp)
				assert.Equal(t, "mock-id", resp["id"])
			},
		},
		{
			Name:   "missing model_id",
			Method: http.MethodPost,
			Path:   "/features",
			Body: []byte(`{
				"geom": "{}"
			}`),
			QueryParams:   map[string]string{"usr_id": "test-user"},
			Handler:       h.Create,
			UseMiddleware: true,
			WantStatus:    http.StatusBadRequest,
		},
		{
			Name:          "invalid JSON",
			Method:        http.MethodPost,
			Path:          "/features",
			Body:          []byte(`{invalid-json}`),
			QueryParams:   map[string]string{"usr_id": "test-user"},
			Handler:       h.Create,
			UseMiddleware: true,
			WantStatus:    http.StatusBadRequest,
		},
		{
			Name:   "unauthorized",
			Method: http.MethodPost,
			Path:   "/features",
			Body: []byte(`{
				"model_id": "model-123",
				"geom": "{}"
			}`),
			Handler:       h.Create,
			UseMiddleware: true,
			WantStatus:    http.StatusUnauthorized,
		},
	}

	testutil.RunEchoHandlerTests(t, cases, auth.RequireUserID())
}

// --------------------------------------------------------------
// Update
// --------------------------------------------------------------

func TestFeatureCtrl_Update(t *testing.T) {
	t.Parallel()

	h := ctrl.NewFeatureCtrl(&stub.StubCommand{}, &stub.StubQuery{})
	id := uuid.NewString()

	cases := []testutil.EchoHandlerCase{
		{
			Name:        "success",
			Method:      http.MethodPatch,
			Path:        "/features/:id",
			ParamNames:  []string{"id"},
			ParamValues: []string{id},
			Body: []byte(`{
				"id": "` + id + `",
				"props": {"foo": "bar"}
			}`),
			QueryParams:   map[string]string{"usr_id": "test-user"},
			Handler:       h.Update,
			UseMiddleware: true,
			WantStatus:    http.StatusNoContent,
		},
		{
			Name:        "mismatched ID",
			Method:      http.MethodPatch,
			Path:        "/features/:id",
			ParamNames:  []string{"id"},
			ParamValues: []string{uuid.NewString()},
			Body: []byte(`{
				"id": "` + uuid.NewString() + `",
				"props": {"foo": "bar"}
			}`),
			QueryParams:   map[string]string{"usr_id": "test-user"},
			Handler:       h.Update,
			UseMiddleware: true,
			WantStatus:    http.StatusBadRequest,
		},
		{
			Name:        "invalid UUID",
			Method:      http.MethodPatch,
			Path:        "/features/:id",
			ParamNames:  []string{"id"},
			ParamValues: []string{"bad-uuid"},
			Body: []byte(`{
				"props": {"foo": "bar"}
			}`),
			QueryParams:   map[string]string{"usr_id": "test-user"},
			Handler:       h.Update,
			UseMiddleware: true,
			WantStatus:    http.StatusBadRequest,
		},
	}

	testutil.RunEchoHandlerTests(t, cases, auth.RequireUserID())
}

// --------------------------------------------------------------
// Delete
// --------------------------------------------------------------

func TestFeatureCtrl_Delete(t *testing.T) {
	t.Parallel()

	h := ctrl.NewFeatureCtrl(&stub.StubCommand{}, &stub.StubQuery{})

	cases := []testutil.EchoHandlerCase{
		{
			Name:          "success",
			Method:        http.MethodDelete,
			Path:          "/features/:id",
			ParamNames:    []string{"id"},
			ParamValues:   []string{uuid.NewString()},
			QueryParams:   map[string]string{"usr_id": "test-user"},
			Handler:       h.Delete,
			UseMiddleware: true,
			WantStatus:    http.StatusNoContent,
		},
		{
			Name:          "invalid UUID",
			Method:        http.MethodDelete,
			Path:          "/features/:id",
			ParamNames:    []string{"id"},
			ParamValues:   []string{"bad-uuid"},
			QueryParams:   map[string]string{"usr_id": "test-user"},
			Handler:       h.Delete,
			UseMiddleware: true,
			WantStatus:    http.StatusBadRequest,
		},
	}

	testutil.RunEchoHandlerTests(t, cases, auth.RequireUserID())
}

// --------------------------------------------------------------
// AddTags / RemoveTags / ListTags
// --------------------------------------------------------------

func TestFeatureCtrl_TagOps(t *testing.T) {
	t.Parallel()

	h := ctrl.NewFeatureCtrl(&stub.StubCommand{}, &stub.StubQuery{})
	featID := uuid.NewString()

	cases := []testutil.EchoHandlerCase{
		{
			Name:          "AddTags success",
			Method:        http.MethodPost,
			Path:          "/features/:id/tags",
			ParamNames:    []string{"id"},
			ParamValues:   []string{featID},
			Body:          []byte(`{"tag_ids": ["tag-1", "tag-2"]}`),
			QueryParams:   map[string]string{"usr_id": "test-user"},
			Handler:       h.AddTags,
			UseMiddleware: true,
			WantStatus:    http.StatusNoContent,
		},
		{
			Name:          "RemoveTags success",
			Method:        http.MethodDelete,
			Path:          "/features/:id/tags",
			ParamNames:    []string{"id"},
			ParamValues:   []string{featID},
			QueryParams:   map[string]string{"usr_id": "test-user"},
			Handler:       h.RemoveTags,
			UseMiddleware: true,
			WantStatus:    http.StatusNoContent,
		},
		{
			Name:          "ListTags success",
			Method:        http.MethodGet,
			Path:          "/features/:id/tags",
			ParamNames:    []string{"id"},
			ParamValues:   []string{featID},
			QueryParams:   map[string]string{"usr_id": "test-user"},
			Handler:       h.ListTags,
			UseMiddleware: true,
			WantStatus:    http.StatusOK,
			WantBodyFunc: func(t testutil.TestHelperT, body []byte) {
				var resp []map[string]any
				_ = json.Unmarshal(body, &resp)
				assert.Len(t, resp, 2)
				assert.Equal(t, "tag-1", resp[0]["id"])
			},
		},
	}

	testutil.RunEchoHandlerTests(t, cases, auth.RequireUserID())
}
