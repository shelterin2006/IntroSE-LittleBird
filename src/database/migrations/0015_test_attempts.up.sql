-- Unified database v6, sections 8.4 and 9.5: the shared FG04 attempt engine gains a 'test' kind.
-- lesson_attempts.target_id stays polymorphic (no FK); a test attempt's form is pinned by its detail
-- row, which can only reference a published manifest and only attach to a 'test' attempt.

ALTER TABLE lesson_attempts DROP CONSTRAINT lesson_attempts_kind_check;
ALTER TABLE lesson_attempts ADD CONSTRAINT lesson_attempts_kind_check
    CHECK (kind IN ('lesson', 'diagnostic', 'test'));
ALTER TABLE lesson_attempts ADD CONSTRAINT lesson_attempts_id_kind_key UNIQUE (id, kind);

CREATE TABLE assessment_attempt_details (
    attempt_id           uuid PRIMARY KEY,
    attempt_kind         text GENERATED ALWAYS AS ('test') STORED,
    form_id              uuid NOT NULL REFERENCES assessment_manifests (form_id) ON DELETE RESTRICT,
    deadline_at          timestamptz,
    time_policy_snapshot jsonb NOT NULL CHECK (jsonb_typeof(time_policy_snapshot) = 'object'),
    FOREIGN KEY (attempt_id, attempt_kind)
        REFERENCES lesson_attempts (id, kind) ON DELETE RESTRICT
);

CREATE INDEX assessment_attempt_details_form_idx ON assessment_attempt_details (form_id);

-- Optional derived projection of the authoritative attempt_results; not a second grader. A missing
-- conversion table yields 'unavailable' with no score rather than a fabricated estimate.
CREATE TABLE assessment_score_summaries (
    attempt_id             uuid PRIMARY KEY
        REFERENCES attempt_results (attempt_id) ON DELETE RESTRICT
        REFERENCES assessment_attempt_details (attempt_id) ON DELETE RESTRICT,
    estimate_status        text NOT NULL CHECK (estimate_status IN ('available', 'unavailable')),
    estimated_score        integer CHECK (estimated_score BETWEEN 10 AND 990),
    listening_score        integer CHECK (listening_score BETWEEN 5 AND 495),
    reading_score          integer CHECK (reading_score BETWEEN 5 AND 495),
    scoring_policy_version varchar(100) NOT NULL CHECK (btrim(scoring_policy_version) <> ''),
    qualifies_full_mock    boolean NOT NULL DEFAULT false,
    created_at             timestamptz NOT NULL DEFAULT now(),
    CHECK ((estimate_status = 'available') = (estimated_score IS NOT NULL)),
    CHECK (estimate_status = 'available' OR NOT qualifies_full_mock)
);
