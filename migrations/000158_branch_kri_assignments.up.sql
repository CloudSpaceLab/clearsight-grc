BEGIN;

CREATE TABLE branch_kri_cycles (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    tenant_id uuid NOT NULL,
    legal_entity_id uuid NOT NULL,
    name text NOT NULL CHECK (name = btrim(name) AND length(name) BETWEEN 3 AND 240),
    reporting_month date NOT NULL CHECK (EXTRACT(DAY FROM reporting_month) = 1),
    submission_deadline date NOT NULL,
    form_template_id uuid NOT NULL,
    form_template_version bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    UNIQUE (tenant_id, legal_entity_id, id, reporting_month),
    FOREIGN KEY (legal_entity_id, tenant_id) REFERENCES legal_entities(id, tenant_id),
    FOREIGN KEY (tenant_id, legal_entity_id, form_template_id, form_template_version)
        REFERENCES monitoring_form_templates(tenant_id, legal_entity_id, id, version),
    CHECK (submission_deadline >= (reporting_month + INTERVAL '1 month')::date)
);

CREATE TABLE branch_kri_returns (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    tenant_id uuid NOT NULL,
    legal_entity_id uuid NOT NULL,
    cycle_id uuid NOT NULL,
    reporting_month date NOT NULL,
    branch_scope_id uuid NOT NULL,
    respondent_principal_id uuid NOT NULL,
    reviewer_principal_id uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    UNIQUE (tenant_id, legal_entity_id, branch_scope_id, reporting_month),
    FOREIGN KEY (tenant_id, legal_entity_id, cycle_id, reporting_month)
        REFERENCES branch_kri_cycles(tenant_id, legal_entity_id, id, reporting_month),
    FOREIGN KEY (tenant_id, legal_entity_id, branch_scope_id)
        REFERENCES organization_scopes(tenant_id, legal_entity_id, id),
    FOREIGN KEY (respondent_principal_id, tenant_id) REFERENCES principals(id, tenant_id),
    FOREIGN KEY (reviewer_principal_id, tenant_id) REFERENCES principals(id, tenant_id),
    CHECK (respondent_principal_id <> reviewer_principal_id)
);

ALTER TABLE branch_kri_returns
    ADD COLUMN state text NOT NULL DEFAULT 'NOT_STARTED' CHECK (state IN ('NOT_STARTED','SUBMITTED','NEEDS_CORRECTION','ACCEPTED')),
    ADD COLUMN version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
    ADD COLUMN current_response_id uuid,
    ADD UNIQUE (tenant_id, legal_entity_id, id),
    ADD FOREIGN KEY (current_response_id, tenant_id) REFERENCES capture_response_revisions(id,tenant_id),
    ADD CHECK ((state = 'NOT_STARTED') = (current_response_id IS NULL));

CREATE TABLE branch_kri_return_events (
    tenant_id uuid NOT NULL,
    legal_entity_id uuid NOT NULL,
    return_id uuid NOT NULL,
    return_version bigint NOT NULL CHECK (return_version > 1),
    action text NOT NULL CHECK (action IN ('SUBMIT','REQUEST_CORRECTION','ACCEPT')),
    actor_id uuid NOT NULL,
    response_id uuid NOT NULL,
    reason text NOT NULL CHECK (char_length(reason) <= 2000),
    occurred_at timestamptz NOT NULL,
    PRIMARY KEY (tenant_id, legal_entity_id, return_id, return_version),
    FOREIGN KEY (tenant_id, legal_entity_id, return_id) REFERENCES branch_kri_returns(tenant_id,legal_entity_id,id),
    FOREIGN KEY (actor_id,tenant_id) REFERENCES principals(id,tenant_id),
    FOREIGN KEY (response_id,tenant_id) REFERENCES capture_response_revisions(id,tenant_id),
    CHECK (action = 'SUBMIT' OR btrim(reason) <> '')
);

CREATE INDEX branch_kri_returns_cycle_idx ON branch_kri_returns(tenant_id, legal_entity_id, cycle_id);

CREATE FUNCTION require_branch_kri_return_scope() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM organization_scopes
        WHERE tenant_id = NEW.tenant_id AND legal_entity_id = NEW.legal_entity_id
          AND id = NEW.branch_scope_id AND kind = 'BRANCH' AND status = 'ACTIVE'
          AND valid_from <= clock_timestamp()
          AND (valid_until IS NULL OR valid_until > clock_timestamp())
    ) THEN
        RAISE EXCEPTION 'Branch KRI returns require an active branch scope' USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER branch_kri_returns_branch_scope
    BEFORE INSERT OR UPDATE OF tenant_id, legal_entity_id, branch_scope_id ON branch_kri_returns
    FOR EACH ROW EXECUTE FUNCTION require_branch_kri_return_scope();

COMMIT;
