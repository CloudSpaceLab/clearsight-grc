BEGIN;
ALTER TABLE branch_kri_cycles DROP CONSTRAINT branch_kri_program_pin, DROP COLUMN program_id, DROP COLUMN program_version, DROP COLUMN program_name;
COMMIT;
