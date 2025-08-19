-- ========================================
-- モデル (st01_model) サンプル登録
-- ========================================
INSERT INTO st01_model (st01_model_name) VALUES
  ('building'),
  ('route'),
  ('landmark');

-- ========================================
-- タグ (st03_tag) サンプル登録
-- ========================================
INSERT INTO st03_tag (st03_tag_name) VALUES
  ('park'),
  ('rail'),
  ('observation'),
  ('stadium'),
  ('walking_path'),
  ('landmark');

-- ========================================
-- フィーチャー (st02_feature) サンプル登録
-- ========================================
INSERT INTO st02_feature (
  st01_model_id, st02_geom, st02_props, st02_obs_time
)
VALUES
  (
    -- Imperial Palace
    (SELECT st01_model_id FROM st01_model WHERE st01_model_name = 'building'),
    ST_GeomFromText('POLYGON((139.752 35.685, 139.754 35.685, 139.754 35.688, 139.752 35.688, 139.752 35.685))', 4326),
    '{"category": "park", "area": "large"}',
    now()
  ),
  (
    -- Yamanote Line
    (SELECT st01_model_id FROM st01_model WHERE st01_model_name = 'route'),
    ST_GeomFromText('LINESTRING(139.702 35.658, 139.710 35.689)', 4326),
    '{"category": "rail", "color": "green"}',
    now()
  ),
  (
    -- Sumida River Path
    (SELECT st01_model_id FROM st01_model WHERE st01_model_name = 'route'),
    ST_GeomFromText('LINESTRING(139.800 35.710, 139.810 35.700)', 4326),
    '{"category": "walking_path", "status": "open"}',
    now()
  ),
  (
    -- National Stadium
    (SELECT st01_model_id FROM st01_model WHERE st01_model_name = 'landmark'),
    ST_GeomFromText('POINT(139.717 35.678)', 4326),
    '{"category": "stadium", "capacity": 68000}',
    now()
  );

-- ========================================
-- フィーチャー × タグ (st04_feature_tag) サンプル登録
-- ========================================
-- Imperial Palace: building + park
INSERT INTO st04_feature_tag (st02_feature_id, st03_tag_id)
SELECT f.st02_feature_id, t.st03_tag_id
FROM st02_feature f, st03_tag t
WHERE f.st02_props->>'category' = 'park' AND t.st03_tag_name = 'park';

-- Yamanote Line: route + rail
INSERT INTO st04_feature_tag (st02_feature_id, st03_tag_id)
SELECT f.st02_feature_id, t.st03_tag_id
FROM st02_feature f, st03_tag t
WHERE f.st02_props->>'category' = 'rail' AND t.st03_tag_name = 'rail';

-- Sumida River Path: route + walking_path
INSERT INTO st04_feature_tag (st02_feature_id, st03_tag_id)
SELECT f.st02_feature_id, t.st03_tag_id
FROM st02_feature f, st03_tag t
WHERE f.st02_props->>'category' = 'walking_path' AND t.st03_tag_name = 'walking_path';

-- National Stadium: landmark + stadium
INSERT INTO st04_feature_tag (st02_feature_id, st03_tag_id)
SELECT f.st02_feature_id, t.st03_tag_id
FROM st02_feature f, st03_tag t
WHERE f.st02_props->>'category' = 'stadium' AND t.st03_tag_name = 'stadium';
