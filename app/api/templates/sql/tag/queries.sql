-- START: FindTagByID
SELECT st03_tag_id, st03_tag_name
FROM st03_tag
WHERE st03_tag_id = :TagID;
-- END

-- START: CreateTag
INSERT INTO st03_tag (st03_tag_id, st03_tag_name)
VALUES (:TagID, :TagName);
-- END

-- START: ListTags
SELECT st03_tag_id, st03_tag_name
FROM st03_tag
WHERE st03_tag_name ILIKE '%' || COALESCE(:Label, '') || '%';
-- END
