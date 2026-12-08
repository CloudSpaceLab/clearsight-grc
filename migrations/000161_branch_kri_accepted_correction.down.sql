BEGIN;
DO $$ BEGIN IF EXISTS(SELECT 1 FROM branch_kri_return_events WHERE action='START_CORRECTION') THEN RAISE EXCEPTION 'Cannot discard saved correction history'; END IF; END $$;
ALTER TABLE branch_kri_return_events DROP CONSTRAINT branch_kri_return_events_action_check;
ALTER TABLE branch_kri_return_events ADD CONSTRAINT branch_kri_return_events_action_check CHECK(action IN ('SUBMIT','REQUEST_CORRECTION','ACCEPT'));
ALTER TABLE branch_kri_returns DROP COLUMN accepted_response_id, DROP COLUMN correction_deadline;
COMMIT;
