-- FG09 UC-VOC-01: isolate learner-entered vocabulary snapshots and source contexts on
-- learner_vocabulary, and support soft-delete so T07 vocabulary_review_events (ON DELETE RESTRICT)
-- are preserved when a learner removes a card from their active notebook.
ALTER TABLE learner_vocabulary
    ADD COLUMN IF NOT EXISTS meaning_vi varchar(2000) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS definition_en varchar(2000) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS ipa varchar(200) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS example_en varchar(2000) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS example_vi varchar(2000) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS context_lesson_id uuid REFERENCES lessons (id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS context_question_id uuid REFERENCES questions (id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS context_teaching_id uuid REFERENCES teachings (id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS context_source_type text
        CHECK (context_source_type IS NULL OR context_source_type IN ('lesson', 'question', 'teaching')),
    ADD COLUMN IF NOT EXISTS context_text varchar(4000),
    ADD COLUMN IF NOT EXISTS context_lesson_title varchar(200),
    ADD COLUMN IF NOT EXISTS context_toeic_part smallint
        CHECK (context_toeic_part IS NULL OR context_toeic_part BETWEEN 1 AND 7),
    ADD COLUMN IF NOT EXISTS context_saved_at timestamptz,
    ADD COLUMN IF NOT EXISTS deleted_at timestamptz;

CREATE INDEX IF NOT EXISTS learner_vocabulary_active_lesson_idx
    ON learner_vocabulary (user_id, context_lesson_id)
    WHERE deleted_at IS NULL AND context_lesson_id IS NOT NULL;
