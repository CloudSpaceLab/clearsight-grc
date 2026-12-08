BEGIN;
ALTER TABLE branch_kri_returns
 ADD COLUMN draft_context jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(draft_context)='object' AND octet_length(draft_context::text)<=131072),
 ADD COLUMN context_version bigint NOT NULL DEFAULT 0 CHECK (context_version>=0);
ALTER TABLE branch_kri_return_events
 ADD COLUMN context jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(context)='object' AND octet_length(context::text)<=131072);
COMMIT;
