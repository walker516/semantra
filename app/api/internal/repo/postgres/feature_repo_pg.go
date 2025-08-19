package postgres

import (
	"api/internal/core"
	"api/pkg/errmsg"
	"api/pkg/logutil"
	"context"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"go.uber.org/zap"
)

// pgRepo implements core.FeatureRepository using PG helper.
type pgRepo struct {
	*PG
}

// NewFeatureRepository returns a new Postgres-backed FeatureRepository.
func NewFeatureRepository(db *sqlx.DB, tmplPath string) core.FeatureRepository {
	return &pgRepo{
		PG: NewPG(db, tmplPath),
	}
}

func (r *pgRepo) List(ctx context.Context, opt core.FeatureListOptions) ([]*core.Feature, error) {
	var feats []*core.Feature

	params := toParams(opt)

	err := r.query(ctx, "ListFeatures", params, func(rows *sqlx.Rows) error {
		for rows.Next() {
			var f core.Feature
			if err := rows.StructScan(&f); err != nil {
				return err
			}
			feats = append(feats, &f)
		}
		return nil
	})

	return feats, err
}

func toParams(opt core.FeatureListOptions) map[string]any {
	p := map[string]any{
		"MinLon": nil, "MinLat": nil, "MaxLon": nil, "MaxLat": nil,
		"ModelID": nil,
	}
	if opt.BBox != nil {
		p["MinLon"], p["MinLat"], p["MaxLon"], p["MaxLat"] =
			opt.BBox[0], opt.BBox[1], opt.BBox[2], opt.BBox[3]
	}
	if opt.ModelID != nil {
		p["ModelID"] = *opt.ModelID
	}
	return p
}

// FindByID fetches a feature by its ID.
func (r *pgRepo) FindByID(ctx context.Context, id string) (*core.Feature, error) {
	params := map[string]any{"FeatureID": id}
	var feat core.Feature

	err := r.query(ctx, "FindByID", params, func(rows *sqlx.Rows) error {
		if rows.Next() {
			if err := rows.StructScan(&feat); err != nil {
				logutil.Error("PG FindByID: scan failed",
					zap.String("feature_id", id),
					zap.Error(err),
				)
				return errmsg.Wrap("ERR_INTERNAL_SERVER", "Failed to scan feature", err)
			}
			logutil.Info("PG FindByID: feature found",
				zap.String("feature_id", feat.ID),
			)
			return nil
		}

		logutil.Warn("PG FindByID: feature not found",
			zap.String("feature_id", id),
		)
		return errmsg.New("ERR_NOT_FOUND", fmt.Sprintf("Feature %s not found", id))
	})

	if err != nil {
		return nil, err
	}
	return &feat, nil
}

// Create inserts a new feature.
func (r *pgRepo) Create(ctx context.Context, f *core.Feature) error {
	params := map[string]any{
		"FeatureID": f.ID,
		"ModelID":   f.ModelID,
		"GeomJSON":  f.Geom,
		"Props":     f.Props,
		"ObsTime":   f.ObsTime,
	}
	_, err := r.exec(ctx, "CreateFeature", params)
	return err
}

// Update updates an existing feature.
func (r *pgRepo) Update(ctx context.Context, f *core.Feature) error {
	params := map[string]any{
		"FeatureID": f.ID,
		"Props":     f.Props,
		"UpdatedAt": time.Now(),
	}
	affected, err := r.exec(ctx, "UpdateFeature", params)
	if err != nil {
		return err
	}
	if affected == 0 {
		return errmsg.New("ERR_NOT_FOUND", fmt.Sprintf("Feature %s not found", f.ID))
	}
	return nil
}

// Delete removes a feature by ID.
func (r *pgRepo) Delete(ctx context.Context, id string) error {
	params := map[string]any{"FeatureID": id}
	affected, err := r.exec(ctx, "DeleteFeature", params)
	if err != nil {
		return err
	}
	if affected == 0 {
		return errmsg.New("ERR_NOT_FOUND", fmt.Sprintf("Feature %s not found", id))
	}
	return nil
}

// AddTags inserts feature-tag relations.
func (r *pgRepo) AddTags(ctx context.Context, featureID string, tagIDs []string) error {
	params := map[string]any{
		"FeatureID": featureID,
		// ここを pq.Array にする
		"TagIDs": pq.Array(tagIDs),
	}
	_, err := r.exec(ctx, "AddFeatureTags", params)
	return err
}

// RemoveTags deletes feature-tag relations.
func (r *pgRepo) RemoveTags(ctx context.Context, featureID string) error {
	params := map[string]any{"FeatureID": featureID}
	_, err := r.exec(ctx, "RemoveFeatureTags", params)
	return err
}

// ListTags returns tags for a feature.
func (r *pgRepo) ListTags(ctx context.Context, featureID string) ([]*core.Tag, error) {
	params := map[string]any{"FeatureID": featureID}
	var tags []*core.Tag

	err := r.query(ctx, "ListFeatureTags", params, func(rows *sqlx.Rows) error {
		for rows.Next() {
			var t core.Tag
			if err := rows.StructScan(&t); err != nil {
				return err
			}
			tags = append(tags, &t)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return tags, nil
}
