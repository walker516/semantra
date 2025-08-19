package cors_test

import (
	"api/internal/mw/cors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
)

// TestNewCORSConfig verifies that the CORS middleware
// automatically handles a preflight request (OPTIONS)
// for a real route when no explicit OPTIONS handler is defined.
func TestNewCORSConfig(t *testing.T) {
	e := echo.New()

	// Register the CORS middleware
	e.Use(cors.NewCORSConfig())

	// Register a real GET route (important!)
	e.GET("/test", func(c echo.Context) error {
		return c.String(http.StatusOK, "OK")
	})

	// Create a preflight OPTIONS request for the GET route
	req := httptest.NewRequest(http.MethodOptions, "/test", nil)
	req.Header.Set("Origin", "http://example.com")
	req.Header.Set("Access-Control-Request-Method", "GET")

	rec := httptest.NewRecorder()

	// Serve the request through Echo's router
	e.ServeHTTP(rec, req)

	// Assert that Echo returns 204 No Content for preflight
	assert.Equal(t, http.StatusNoContent, rec.Code)

	// Verify CORS headers
	assert.Equal(t, "*", rec.Header().Get("Access-Control-Allow-Origin"))
	assert.Contains(t, rec.Header().Get("Access-Control-Allow-Methods"), "GET")
	assert.Contains(t, rec.Header().Get("Access-Control-Allow-Methods"), "POST")
	assert.Contains(t, rec.Header().Get("Access-Control-Allow-Methods"), "OPTIONS")
	assert.Contains(t, rec.Header().Get("Access-Control-Allow-Headers"), "Origin")
	assert.Contains(t, rec.Header().Get("Access-Control-Allow-Headers"), "Content-Type")
	assert.Contains(t, rec.Header().Get("Access-Control-Allow-Headers"), "Authorization")
}
