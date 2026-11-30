BEGIN;
DO $$ BEGIN
 IF EXISTS (SELECT 1 FROM form_question_runs) THEN RAISE EXCEPTION 'Export saved question checks before dropping history'; END IF;
END $$;
DROP TABLE form_question_runs;
COMMIT;
