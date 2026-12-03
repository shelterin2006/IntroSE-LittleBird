DROP VIEW IF EXISTS question_classification;
CREATE VIEW question_classification AS
SELECT q.id AS question_id, q.lesson_id, l.toeic_part, l.skill
FROM questions q
JOIN lessons l ON l.id = q.lesson_id;

DROP INDEX IF EXISTS questions_difficulty_idx;
ALTER TABLE questions
    DROP CONSTRAINT IF EXISTS questions_lesson_source_number_key,
    DROP CONSTRAINT IF EXISTS questions_difficulty_status_pair,
    DROP COLUMN IF EXISTS difficulty_status,
    DROP COLUMN IF EXISTS difficulty_level,
    DROP COLUMN IF EXISTS source_number;
DROP TABLE IF EXISTS question_difficulty_levels;
