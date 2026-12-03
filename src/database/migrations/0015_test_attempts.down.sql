-- Restoring the two-kind CHECK fails while any 'test' attempt exists; test history is never deleted
-- to make a rollback succeed.
DROP TABLE IF EXISTS assessment_score_summaries;
DROP TABLE IF EXISTS assessment_attempt_details;
ALTER TABLE lesson_attempts DROP CONSTRAINT IF EXISTS lesson_attempts_id_kind_key;
ALTER TABLE lesson_attempts DROP CONSTRAINT lesson_attempts_kind_check;
ALTER TABLE lesson_attempts ADD CONSTRAINT lesson_attempts_kind_check
    CHECK (kind IN ('lesson', 'diagnostic'));
