// internal/core/feature.go
package core

import (
	"api/pkg/nullutil"
	"time"
)

// --------------- entity -----------------
type Feature struct {
	ID        string            `db:"st02_feature_id"  json:"id"`
	ModelID   string            `db:"st01_model_id"    json:"model_id"`
	Geom      string            `db:"geom"`
	Props     nullutil.JSONBMap `db:"st02_props"       json:"props"`
	ObsTime   *time.Time        `db:"st02_obs_time"    json:"obs_time,omitempty"`
	CreatedAt time.Time         `db:"st02_created_at"  json:"created_at"`
	UpdatedAt time.Time         `db:"st02_updated_at"  json:"updated_at"`
}

// -------------- query options -----------
//   - if BBox == nil   → 空間フィルタ無し
//   - if ModelID == nil→ モデルフィルタ無し
type FeatureListOptions struct {
	BBox    *[4]float64 // [minLon,minLat,maxLon,maxLat]
	ModelID *string
	Query   *string // reserved for full-text search
}
