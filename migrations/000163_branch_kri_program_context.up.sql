BEGIN;
ALTER TABLE branch_kri_cycles ADD COLUMN program_id uuid, ADD COLUMN program_version bigint, ADD COLUMN program_name text NOT NULL DEFAULT '' CHECK(length(program_name)<=500);
ALTER TABLE branch_kri_cycles ADD CONSTRAINT branch_kri_program_pin CHECK ((program_id IS NULL AND program_version IS NULL AND program_name='') OR (program_id IS NOT NULL AND program_version>0 AND program_name<>''));
COMMIT;
