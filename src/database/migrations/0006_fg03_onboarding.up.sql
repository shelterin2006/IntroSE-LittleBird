-- FG03 persisted learner profile preferences and onboarding completion snapshot.
-- Diagnostic answer authority remains in FG04 attempts/results; this table stores only the
-- onboarding summary selected or confirmed by the learner.

ALTER TABLE profiles
    ADD COLUMN occupation varchar(100) NOT NULL DEFAULT '',
    ADD COLUMN avatar_key varchar(100);

CREATE TABLE onboarding (
    user_id                    uuid PRIMARY KEY REFERENCES profiles (user_id) ON DELETE CASCADE,
    target_score               smallint NOT NULL CHECK (target_score BETWEEN 10 AND 990 AND target_score % 5 = 0),
    daily_minutes              smallint NOT NULL CHECK (daily_minutes BETWEEN 5 AND 180),
    learning_motivation        text NOT NULL CHECK (learning_motivation IN
                                    ('graduation','job_application','career_promotion','self_improvement')),
    exam_date                  date,
    current_level              varchar(100) NOT NULL CHECK (btrim(current_level) <> ''),
    evaluated_band             varchar(50) NOT NULL CHECK (btrim(evaluated_band) <> ''),
    assessment_skipped         boolean NOT NULL DEFAULT false,
    diagnostic_correct_count   integer NOT NULL CHECK (diagnostic_correct_count >= 0),
    diagnostic_total_count     integer NOT NULL CHECK (diagnostic_total_count >= 0),
    diagnostic_skipped_count   integer NOT NULL CHECK (diagnostic_skipped_count >= 0),
    listening_correct_count    integer NOT NULL CHECK (listening_correct_count >= 0),
    listening_total_count      integer NOT NULL CHECK (listening_total_count >= 0),
    reading_correct_count      integer NOT NULL CHECK (reading_correct_count >= 0),
    reading_total_count        integer NOT NULL CHECK (reading_total_count >= 0),
    completed_at               timestamptz NOT NULL DEFAULT now(),
    updated_at                 timestamptz NOT NULL DEFAULT now(),
    CHECK (diagnostic_correct_count <= diagnostic_total_count),
    CHECK (diagnostic_skipped_count <= diagnostic_total_count),
    CHECK (listening_correct_count <= listening_total_count),
    CHECK (reading_correct_count <= reading_total_count),
    CHECK (listening_total_count + reading_total_count = diagnostic_total_count),
    CHECK (listening_correct_count + reading_correct_count = diagnostic_correct_count)
);
