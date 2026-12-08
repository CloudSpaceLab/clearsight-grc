BEGIN;
ALTER TABLE branch_kri_returns DROP COLUMN region, DROP COLUMN directorate;
COMMIT;
