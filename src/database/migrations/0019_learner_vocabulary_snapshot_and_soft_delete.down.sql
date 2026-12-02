DROP INDEX IF EXISTS learner_vocabulary_active_lesson_idx;

ALTER TABLE learner_vocabulary
    DROP COLUMN IF EXISTS deleted_at,
    DROP COLUMN IF EXISTS context_saved_at,
    DROP COLUMN IF EXISTS context_toeic_part,
    DROP COLUMN IF EXISTS context_lesson_title,
    DROP COLUMN IF EXISTS context_text,
    DROP COLUMN IF EXISTS context_source_type,
    DROP COLUMN IF EXISTS context_teaching_id,
    DROP COLUMN IF EXISTS context_question_id,
    DROP COLUMN IF EXISTS context_lesson_id,
    DROP COLUMN IF EXISTS example_vi,
    DROP COLUMN IF EXISTS example_en,
    DROP COLUMN IF EXISTS ipa,
    DROP COLUMN IF EXISTS definition_en,
    DROP COLUMN IF EXISTS meaning_vi;
