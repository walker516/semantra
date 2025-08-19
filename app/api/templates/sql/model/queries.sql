-- START: FindModelByID
SELECT st01_model_id, st01_model_name
FROM st01_model
WHERE st01_model_id = :ModelID;
-- END

-- START: ListModels
SELECT st01_model_id, st01_model_name
FROM st01_model;
-- END
