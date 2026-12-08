BEGIN;
ALTER TABLE branch_kri_returns ADD COLUMN region text NOT NULL DEFAULT '' CHECK(length(region)<=160), ADD COLUMN directorate text NOT NULL DEFAULT '' CHECK(length(directorate)<=160);
COMMIT;
