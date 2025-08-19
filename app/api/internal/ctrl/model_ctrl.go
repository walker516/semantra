package ctrl

import (
	"api/internal/flow/query"
	"api/pkg/errmsg"
	"net/http"

	"github.com/labstack/echo/v4"
)

type ModelCtrl struct {
	qryFlow query.ModelQueryFlow
}

func NewModelCtrl(qry query.ModelQueryFlow) *ModelCtrl {
	return &ModelCtrl{
		qryFlow: qry,
	}
}

// List handles GET /models
func (h *ModelCtrl) List(c echo.Context) error {
	models, err := h.qryFlow.List(c.Request().Context())
	if err != nil {
		return errmsg.Respond(c, err)
	}

	return c.JSON(http.StatusOK, models)
}
