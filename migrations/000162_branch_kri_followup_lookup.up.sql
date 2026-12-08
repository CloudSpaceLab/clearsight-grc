BEGIN;
CREATE INDEX branch_kri_matter_source_idx ON matters(tenant_id,legal_entity_id,source_id,created_at DESC,id DESC) WHERE source_type='BRANCH_KRI_RETURN';
COMMIT;
