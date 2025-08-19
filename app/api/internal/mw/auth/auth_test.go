package auth_test

import (
	authmw "api/internal/mw/auth"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
)

// TestRequireUserID checks that the RequireUserID middleware
// allows requests with usr_id and rejects requests without it.
func TestRequireUserID(t *testing.T) {
	e := echo.New()

	// Case: usr_id is present
	ctx := e.NewContext(
		httptest.NewRequest(http.MethodGet, "/?usr_id=123", nil),
		httptest.NewRecorder(),
	)
	handler := echo.HandlerFunc(func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	err := authmw.RequireUserID()(handler)(ctx)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, ctx.Response().Status)

	// Case: usr_id is missing
	ctx = e.NewContext(
		httptest.NewRequest(http.MethodGet, "/", nil),
		httptest.NewRecorder(),
	)
	handler = echo.HandlerFunc(func(c echo.Context) error {
		return c.String(http.StatusOK, "should not reach")
	})

	_ = authmw.RequireUserID()(handler)(ctx)
	assert.Equal(t, http.StatusUnauthorized, ctx.Response().Status)
}
