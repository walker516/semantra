package ctrl

import (
	"api/internal/core"
	"api/internal/flow/command"
	"api/internal/flow/query"
	"api/pkg/errmsg"
	"net/http"

	"github.com/labstack/echo/v4"
)

type TagCtrl struct {
	cmdFlow command.TagCommandFlow
	qryFlow query.TagQueryFlow
}

func NewTagCtrl(cmd command.TagCommandFlow, qry query.TagQueryFlow) *TagCtrl {
	return &TagCtrl{
		cmdFlow: cmd,
		qryFlow: qry,
	}
}

// Create handles POST /tags
func (h *TagCtrl) Create(c echo.Context) error {
	var req core.Tag
	if err := c.Bind(&req); err != nil {
		return errmsg.Respond(c, errmsg.New("ERR_BAD_REQUEST", "Invalid request body"))
	}
	if req.Name == "" {
		return errmsg.Respond(c, errmsg.New("ERR_BAD_REQUEST", "name is required"))
	}

	id, err := h.cmdFlow.Create(c.Request().Context(), &req)
	if err != nil {
		return errmsg.Respond(c, err)
	}

	return c.JSON(http.StatusCreated, map[string]any{"id": id})
}

// List handles GET /tags
func (h *TagCtrl) List(c echo.Context) error {
	var label *string
	if val := c.QueryParam("label"); val != "" {
		label = &val
	}

	tags, err := h.qryFlow.List(c.Request().Context(), label)
	if err != nil {
		return errmsg.Respond(c, err)
	}

	return c.JSON(http.StatusOK, tags)
}
