BEGIN;
ALTER TABLE branch_kri_returns ADD COLUMN accepted_response_id uuid, ADD COLUMN correction_deadline timestamptz,
 ADD FOREIGN KEY (accepted_response_id,tenant_id) REFERENCES capture_response_revisions(id,tenant_id);
UPDATE branch_kri_returns SET accepted_response_id=current_response_id WHERE state='ACCEPTED';
ALTER TABLE branch_kri_return_events DROP CONSTRAINT branch_kri_return_events_action_check;
ALTER TABLE branch_kri_return_events ADD CONSTRAINT branch_kri_return_events_action_check CHECK(action IN ('SUBMIT','REQUEST_CORRECTION','ACCEPT','START_CORRECTION'));
COMMIT;
