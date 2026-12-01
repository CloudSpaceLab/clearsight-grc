BEGIN;
CREATE TABLE form_question_runs (
 id uuid PRIMARY KEY,
 tenant_id uuid NOT NULL REFERENCES tenants(id),
 legal_entity_id uuid NOT NULL,
 principal_id uuid NOT NULL,
 executed_at timestamptz NOT NULL,
 receipt jsonb NOT NULL
);
CREATE INDEX form_question_runs_scope_time ON form_question_runs(tenant_id,legal_entity_id,principal_id,executed_at DESC,id DESC);
COMMIT;
