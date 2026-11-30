BEGIN;
CREATE TABLE capture_offline_returns(
 id uuid PRIMARY KEY,
 tenant_id uuid NOT NULL REFERENCES tenants(id),
 legal_entity_id uuid NOT NULL,
 distribution_id uuid NOT NULL REFERENCES capture_form_distributions(id),
 recipient_id uuid NOT NULL REFERENCES capture_distribution_recipients(id),
 request_id uuid NOT NULL REFERENCES capture_requests(id),
 coordinator_id uuid NOT NULL,
 form_revision bigint NOT NULL,
 state text NOT NULL CHECK(state IN ('ISSUED','RECEIVED','SUBMITTED')),
 version bigint NOT NULL DEFAULT 1,
 response jsonb,
 response_sha256 text,
 received_at timestamptz,
 submitted_at timestamptz,
 revision_id uuid REFERENCES capture_response_revisions(id),
 UNIQUE(distribution_id,recipient_id)
);
CREATE INDEX capture_offline_returns_scope ON capture_offline_returns(tenant_id,legal_entity_id,distribution_id);
COMMIT;
