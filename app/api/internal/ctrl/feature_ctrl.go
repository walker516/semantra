package ctrl

import (
	"api/internal/core"
	"api/internal/flow/command"
	"api/internal/flow/query"
	"api/pkg/errmsg"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type FeatureCtrl struct {
	cmdFlow command.FeatureCommandFlow
	qryFlow query.FeatureQueryFlow
}

func NewFeatureCtrl(cmd command.FeatureCommandFlow, qry query.FeatureQueryFlow) *FeatureCtrl {
	return &FeatureCtrl{
		cmdFlow: cmd,
		qryFlow: qry,
	}
}

// List handles GET /features
func (h *FeatureCtrl) List(c echo.Context) error {
	// --- bbox ---------------------------------------------------
	var bboxPtr *[4]float64
	if raw := c.QueryParam("bbox"); raw != "" {
		coords, err := parseBBoxParam(raw) // []float64{minLon, …}
		if err != nil {
			return errmsg.Respond(c, errmsg.New("ERR_BAD_REQUEST", "Invalid bbox param"))
		}
		b := [4]float64{coords[0], coords[1], coords[2], coords[3]}
		bboxPtr = &b
	}

	// --- model_id ----------------------------------------------
	var modelIDPtr *string
	if v := c.QueryParam("model_id"); v != "" {
		modelIDPtr = &v
	}

	opt := core.FeatureListOptions{
		BBox:    bboxPtr,
		ModelID: modelIDPtr,
	}

	feats, err := h.qryFlow.List(c.Request().Context(), opt)
	if err != nil {
		return errmsg.Respond(c, err)
	}
	return c.JSON(http.StatusOK, feats)
}

func parseBBoxParam(bboxStr string) ([4]float64, error) {
	parts := strings.Split(bboxStr, ",")
	if len(parts) != 4 {
		return [4]float64{}, fmt.Errorf("invalid bbox")
	}
	var bbox [4]float64
	for i, s := range parts {
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return bbox, err
		}
		bbox[i] = v
	}
	return bbox, nil
}

// GetByID handles GET /features/:id
// Get a feature by its ID.
func (h *FeatureCtrl) GetByID(c echo.Context) error {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		return errmsg.Respond(c, errmsg.New("ERR_BAD_REQUEST", "Invalid ID format"))
	}

	feat, err := h.qryFlow.GetByID(c.Request().Context(), id)
	if err != nil {
		return errmsg.Respond(c, err)
	}

	return c.JSON(http.StatusOK, feat)
}

// Create handles POST /features
// Create a new feature.
func (h *FeatureCtrl) Create(c echo.Context) error {
	var req core.Feature
	if err := c.Bind(&req); err != nil {
		return errmsg.Respond(c, errmsg.New("ERR_BAD_REQUEST", "Invalid request body"))
	}

	// Validate required fields
	if req.ModelID == "" {
		return errmsg.Respond(c, errmsg.New("ERR_BAD_REQUEST", "model_id is required"))
	}

	id, err := h.cmdFlow.Create(c.Request().Context(), &req)
	if err != nil {
		return errmsg.Respond(c, err)
	}

	return c.JSON(http.StatusCreated, map[string]any{"id": id})
}

// Update handles PATCH /features/:id
// Update an existing feature.
func (h *FeatureCtrl) Update(c echo.Context) error {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		return errmsg.Respond(c, errmsg.New("ERR_BAD_REQUEST", "Invalid ID format"))
	}

	var req core.Feature
	if err := c.Bind(&req); err != nil {
		return errmsg.Respond(c, errmsg.New("ERR_BAD_REQUEST", "Invalid request body"))
	}

	// Ensure path ID and body ID match if both are set
	if req.ID != "" && req.ID != id {
		return errmsg.Respond(c, errmsg.New("ERR_BAD_REQUEST", "ID mismatch"))
	}

	req.ID = id

	if err := h.cmdFlow.Update(c.Request().Context(), &req); err != nil {
		return errmsg.Respond(c, err)
	}

	return c.NoContent(http.StatusNoContent)
}

// Delete handles DELETE /features/:id
// Delete a feature by its ID.
func (h *FeatureCtrl) Delete(c echo.Context) error {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		return errmsg.Respond(c, errmsg.New("ERR_BAD_REQUEST", "Invalid ID format"))
	}

	if err := h.cmdFlow.Delete(c.Request().Context(), id); err != nil {
		return errmsg.Respond(c, err)
	}

	return c.NoContent(http.StatusNoContent)
}

// AddTags handles POST /features/:id/tags
func (h *FeatureCtrl) AddTags(c echo.Context) error {
	id := c.Param("id")
	var req struct {
		TagIDs []string `json:"tag_ids"`
	}
	if err := c.Bind(&req); err != nil || len(req.TagIDs) == 0 {
		return errmsg.Respond(c, errmsg.New("ERR_BAD_REQUEST", "tag_ids required"))
	}
	if err := h.cmdFlow.AddTags(c.Request().Context(), id, req.TagIDs); err != nil {
		return errmsg.Respond(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}

// RemoveTags handles DELETE /features/:id/tags
func (h *FeatureCtrl) RemoveTags(c echo.Context) error {
	id := c.Param("id")
	if err := h.cmdFlow.RemoveTags(c.Request().Context(), id); err != nil {
		return errmsg.Respond(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}

// ListTags handles GET /features/:id/tags
func (h *FeatureCtrl) ListTags(c echo.Context) error {
	id := c.Param("id")
	tags, err := h.qryFlow.ListTags(c.Request().Context(), id)
	if err != nil {
		return errmsg.Respond(c, err)
	}
	return c.JSON(http.StatusOK, tags)
}
