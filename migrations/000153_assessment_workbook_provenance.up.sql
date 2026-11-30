BEGIN;
ALTER TABLE capture_response_drafts ADD COLUMN workbook_cells jsonb NOT NULL DEFAULT '{}'::jsonb
    CHECK (jsonb_typeof(workbook_cells) = 'object');
COMMIT;
