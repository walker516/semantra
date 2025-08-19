-- ========================================
-- Extension: PostGIS + UUID
-- ========================================
CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ========================================
-- モデルテーブル (st01_model)
-- ========================================
CREATE TABLE IF NOT EXISTS st01_model (
  st01_model_id   UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  st01_model_name TEXT NOT NULL UNIQUE
);

-- ========================================
-- フィーチャーテーブル (st02_feature)
-- ========================================
CREATE TABLE IF NOT EXISTS st02_feature (
  st02_feature_id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  st01_model_id   UUID NOT NULL REFERENCES st01_model(st01_model_id) ON DELETE CASCADE,
  st02_geom       GEOMETRY(Geometry, 4326) NOT NULL,
  st02_props      JSONB DEFAULT '{}'::jsonb,
  st02_obs_time   TIMESTAMPTZ,
  st02_created_at TIMESTAMPTZ DEFAULT now(),
  st02_updated_at TIMESTAMPTZ DEFAULT now()
);

-- ========================================
-- タグマスター (st03_tag)
-- ========================================
CREATE TABLE IF NOT EXISTS st03_tag (
  st03_tag_id   UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  st03_tag_name TEXT NOT NULL UNIQUE
);

-- ========================================
-- 多対多リレーション: フィーチャー×タグ (st04_feature_tag)
-- ========================================
CREATE TABLE IF NOT EXISTS st04_feature_tag (
  st02_feature_id UUID REFERENCES st02_feature(st02_feature_id) ON DELETE CASCADE,
  st03_tag_id     UUID REFERENCES st03_tag(st03_tag_id) ON DELETE CASCADE,
  PRIMARY KEY (st02_feature_id, st03_tag_id)
);

-- ========================================
-- フィーチャーログテーブル (st05_feature_log)
-- ========================================
CREATE TABLE IF NOT EXISTS st05_feature_log (
  st05_log_id     BIGSERIAL PRIMARY KEY,
  st02_feature_id   UUID NOT NULL REFERENCES st02_feature(st02_feature_id) ON DELETE CASCADE,
  st05_op         TEXT, -- INSERT/UPDATE/DELETE
  st05_before     JSONB,
  st05_after      JSONB,
  st05_ts         TIMESTAMPTZ DEFAULT now()
);

-- ========================================
-- インデックス
-- ========================================
CREATE INDEX IF NOT EXISTS idx_st02_feature_geom ON st02_feature USING GIST (st02_geom);
CREATE INDEX IF NOT EXISTS idx_st02_feature_props ON st02_feature USING GIN (st02_props jsonb_path_ops);
