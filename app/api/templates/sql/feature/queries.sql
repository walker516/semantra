-- START: ListFeatures
SELECT
  st02_feature_id,
  st01_model_id,
  ST_AsGeoJSON(st02_geom) AS geom,
  st02_props,
  st02_obs_time,
  st02_created_at,
  st02_updated_at
FROM st02_feature
WHERE
  (ST_Intersects(
     st02_geom,
     ST_MakeEnvelope(:MinLon::float8,
                     :MinLat::float8,
                     :MaxLon::float8,
                     :MaxLat::float8, 4326)
   )
   OR (:MinLon::float8 IS NULL))
  AND (:ModelID::uuid IS NULL
       OR st01_model_id = :ModelID::uuid);
-- END


-- START: FindByID
SELECT st02_feature_id,
       st01_model_id,
       ST_AsGeoJSON(st02_geom)  AS geom,
       st02_props,
       st02_obs_time,
       st02_created_at,
       st02_updated_at
FROM   st02_feature
WHERE  st02_feature_id = :FeatureID
-- END

-- START: CreateFeature
INSERT INTO st02_feature (
  st02_feature_id, st01_model_id, st02_geom, st02_props, st02_obs_time
)
VALUES (
  :FeatureID, :ModelID, ST_SetSRID(ST_GeomFromGeoJSON(:GeomJSON), 4326), :Props, :ObsTime
);
-- END

-- START: UpdateFeature
UPDATE st02_feature
SET st02_props = :Props,
    st02_updated_at = :UpdatedAt
WHERE st02_feature_id = :FeatureID;
-- END

-- START: DeleteFeature
DELETE FROM st02_feature
WHERE st02_feature_id = :FeatureID;
-- END

-- START: AddFeatureTags
INSERT INTO st04_feature_tag (st02_feature_id, st03_tag_id)
VALUES (:FeatureID, UNNEST(:TagIDs));
-- END

-- START: RemoveFeatureTags
DELETE FROM st04_feature_tag
WHERE st02_feature_id = :FeatureID;
-- END

-- START: ListFeatureTags
-- st04_feature_tag 経由で feature に紐付く tag 一覧
SELECT
  t.st03_tag_id,
  t.st03_tag_name
FROM
  st03_tag t
JOIN
  st04_feature_tag ft ON t.st03_tag_id = ft.st03_tag_id
WHERE
  ft.st02_feature_id = :FeatureID;
-- END
