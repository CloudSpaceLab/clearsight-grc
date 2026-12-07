BEGIN;
ALTER TABLE capture_response_revisions
    DROP CONSTRAINT capture_response_revisions_achieved_assurance_check,
    ADD CONSTRAINT capture_response_revisions_achieved_assurance_check
        CHECK (achieved_assurance IN ('LINK_POSSESSION','EMAIL_VERIFIED','INTERNAL_IDENTITY'));
COMMIT;
