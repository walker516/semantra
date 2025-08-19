package route

import (
	"api/internal/ctrl"
	"api/internal/flow"
	"api/internal/mw/auth"
	"api/internal/mw/cors"
	"api/internal/repo"
	"net/http"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
)

type Router struct {
	echo       *echo.Echo
	db         *sqlx.DB
	ctrls      *ctrl.Ctrls
	middleware *Middleware
}

type Middleware struct {
	Auth echo.MiddlewareFunc
	CORS echo.MiddlewareFunc
}

func NewRouter(e *echo.Echo, db *sqlx.DB) *Router {
	return &Router{
		echo: e,
		db:   db,
	}
}

func (r *Router) SetupRoutes() {
	r.setupMiddleware()
	r.setupHandlers()
	r.registerRoutes()
}

func (r *Router) setupMiddleware() {
	r.middleware = &Middleware{
		Auth: auth.RequireUserID(),
		CORS: cors.NewCORSConfig(),
	}
	r.echo.Use(r.middleware.CORS)
}

func (r *Router) setupHandlers() {
	repos := repo.NewRepositories(r.db)
	flow := flow.NewFlows(repos)
	r.ctrls = ctrl.NewCtrls(flow)
}

func (r *Router) registerRoutes() {
	r.echo.OPTIONS("/*", func(c echo.Context) error {
		return c.NoContent(http.StatusNoContent)
	})

	api := r.echo.Group("/api/v1")

	// ------------------------------
	// Feature Resource
	// ------------------------------
	api.OPTIONS("/features", func(c echo.Context) error { return c.NoContent(http.StatusNoContent) })
	api.OPTIONS("/features/:id", func(c echo.Context) error { return c.NoContent(http.StatusNoContent) })

	api.GET("/features", r.ctrls.Feature.List, r.middleware.Auth)
	api.GET("/features/:id", r.ctrls.Feature.GetByID, r.middleware.Auth)
	api.POST("/features", r.ctrls.Feature.Create, r.middleware.Auth)
	api.PATCH("/features/:id", r.ctrls.Feature.Update, r.middleware.Auth)
	api.DELETE("/features/:id", r.ctrls.Feature.Delete, r.middleware.Auth)
	api.POST("/features/:id/tags", r.ctrls.Feature.AddTags)
	api.DELETE("/features/:id/tags", r.ctrls.Feature.RemoveTags)
	api.GET("/features/:id/tags", r.ctrls.Feature.ListTags)

	// ------------------------------
	// Tag Resource
	// ------------------------------
	api.OPTIONS("/tags", func(c echo.Context) error { return c.NoContent(http.StatusNoContent) })

	api.GET("/tags", r.ctrls.Tag.List, r.middleware.Auth)
	api.POST("/tags", r.ctrls.Tag.Create, r.middleware.Auth)

	// ------------------------------
	// Model Resource
	// ------------------------------
	api.OPTIONS("/models", func(c echo.Context) error { return c.NoContent(http.StatusNoContent) })

	api.GET("/models", r.ctrls.Model.List, r.middleware.Auth)
}
