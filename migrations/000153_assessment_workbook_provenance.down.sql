BEGIN;
DO $$ BEGIN
    IF EXISTS (SELECT 1 FROM capture_response_drafts WHERE workbook_cells <> '{}'::jsonb) THEN
        RAISE EXCEPTION 'Export retained workbook source cells before dropping the column';
    END IF;
END $$;
ALTER TABLE capture_response_drafts DROP COLUMN workbook_cells;
COMMIT;
