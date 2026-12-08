BEGIN;
DROP TABLE branch_kri_return_events;
DROP TABLE branch_kri_returns;
DROP FUNCTION require_branch_kri_return_scope();
DROP TABLE branch_kri_cycles;
COMMIT;
