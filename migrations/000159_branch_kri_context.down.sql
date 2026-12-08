BEGIN;
ALTER TABLE branch_kri_return_events DROP COLUMN context;
ALTER TABLE branch_kri_returns DROP COLUMN context_version,DROP COLUMN draft_context;
COMMIT;
