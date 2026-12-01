BEGIN;
CREATE TABLE program_requirement_conclusions (
    id uuid PRIMARY KEY,
    tenant_id uuid NOT NULL REFERENCES tenants(id),
    legal_entity_id uuid NOT NULL,
    program_id uuid NOT NULL REFERENCES programs(id),
    requirement_id uuid NOT NULL REFERENCES program_requirements(id),
    requirement_version bigint NOT NULL CHECK (requirement_version > 0),
    request_id uuid NOT NULL REFERENCES capture_requests(id),
    submission_id uuid NOT NULL REFERENCES capture_submissions(id),
    review_id uuid NOT NULL REFERENCES capture_submission_reviews(id),
    reviewed_by uuid NOT NULL,
    conclusion text NOT NULL CHECK (conclusion IN ('SATISFIED', 'PARTIALLY_SATISFIED', 'NOT_SATISFIED')),
    rationale text NOT NULL CHECK (char_length(trim(rationale)) BETWEEN 10 AND 2000),
    created_at timestamptz NOT NULL,
    UNIQUE (tenant_id, legal_entity_id, requirement_id, requirement_version, submission_id, review_id)
);

CREATE INDEX program_requirement_conclusions_program_idx
    ON program_requirement_conclusions (tenant_id, legal_entity_id, program_id, requirement_id);
COMMIT;
