-- FG04 durable lesson manifests, attempt membership, answers, results and FG03 extension.
-- Lock order: lessons (ascending id) -> lesson_attempts -> answers/results.

CREATE TABLE fg04_lesson_manifests (
    lesson_id        uuid PRIMARY KEY REFERENCES lessons (id) ON DELETE RESTRICT,
    content_version  integer NOT NULL CHECK (content_version > 0),
    payload          jsonb NOT NULL CHECK (jsonb_typeof(payload) = 'object'),
    form_id          text,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE lesson_attempts (
    id               uuid PRIMARY KEY,
    owner_id         uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    kind             text NOT NULL CHECK (kind IN ('lesson', 'diagnostic')),
    target_id        uuid NOT NULL,
    content_version  integer NOT NULL CHECK (content_version > 0),
    status           text NOT NULL CHECK (status IN ('in_progress', 'submitted')),
    manifest         jsonb NOT NULL CHECK (jsonb_typeof(manifest) = 'object'),
    started_at       timestamptz NOT NULL,
    submitted_at     timestamptz,
    CHECK ((status = 'in_progress' AND submitted_at IS NULL)
        OR (status = 'submitted' AND submitted_at IS NOT NULL))
);

CREATE INDEX lesson_attempts_owner_started_idx ON lesson_attempts (owner_id, started_at DESC);
CREATE INDEX lesson_attempts_target_idx ON lesson_attempts (kind, target_id);

CREATE TABLE attempt_groups (
    attempt_id       uuid NOT NULL REFERENCES lesson_attempts (id) ON DELETE CASCADE,
    group_id         uuid NOT NULL,
    group_version    integer NOT NULL CHECK (group_version > 0),
    position         integer NOT NULL CHECK (position > 0),
    payload          jsonb NOT NULL CHECK (jsonb_typeof(payload) = 'object'),
    PRIMARY KEY (attempt_id, group_id, group_version),
    UNIQUE (attempt_id, position)
);

CREATE TABLE attempt_items (
    attempt_id       uuid NOT NULL REFERENCES lesson_attempts (id) ON DELETE CASCADE,
    question_id      uuid NOT NULL REFERENCES questions (id) ON DELETE RESTRICT,
    question_version integer NOT NULL CHECK (question_version > 0),
    group_id         uuid NOT NULL,
    group_version    integer NOT NULL,
    position         integer NOT NULL CHECK (position > 0),
    payload          jsonb NOT NULL CHECK (jsonb_typeof(payload) = 'object'),
    PRIMARY KEY (attempt_id, question_id, question_version),
    UNIQUE (attempt_id, question_id),
    UNIQUE (attempt_id, group_id, position),
    FOREIGN KEY (attempt_id, group_id, group_version)
        REFERENCES attempt_groups (attempt_id, group_id, group_version) ON DELETE CASCADE
);

CREATE TABLE attempt_resources (
    attempt_id       uuid NOT NULL REFERENCES lesson_attempts (id) ON DELETE CASCADE,
    resource_id      uuid NOT NULL,
    resource_version integer NOT NULL CHECK (resource_version > 0),
    group_id         uuid NOT NULL,
    group_version    integer NOT NULL,
    position         integer NOT NULL CHECK (position > 0),
    payload          jsonb NOT NULL CHECK (jsonb_typeof(payload) = 'object'),
    PRIMARY KEY (attempt_id, resource_id, resource_version),
    UNIQUE (attempt_id, group_id, position),
    FOREIGN KEY (attempt_id, group_id, group_version)
        REFERENCES attempt_groups (attempt_id, group_id, group_version) ON DELETE CASCADE
);

CREATE TABLE attempt_answers (
    attempt_id         uuid NOT NULL,
    question_id        uuid NOT NULL,
    selected_option_id uuid NOT NULL,
    updated_at         timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (attempt_id, question_id),
    FOREIGN KEY (attempt_id, question_id)
        REFERENCES attempt_items (attempt_id, question_id) ON DELETE CASCADE,
    FOREIGN KEY (question_id, selected_option_id)
        REFERENCES question_options (question_id, id) ON DELETE RESTRICT
);

CREATE TABLE attempt_results (
    attempt_id                uuid PRIMARY KEY REFERENCES lesson_attempts (id) ON DELETE RESTRICT,
    schema_version            integer NOT NULL CHECK (schema_version = 1),
    total_count               integer NOT NULL CHECK (total_count > 0),
    correct_count             integer NOT NULL CHECK (correct_count >= 0),
    incorrect_answered_count  integer NOT NULL CHECK (incorrect_answered_count >= 0),
    unanswered_count          integer NOT NULL CHECK (unanswered_count >= 0),
    payload                   jsonb NOT NULL CHECK (jsonb_typeof(payload) = 'object'),
    created_at                timestamptz NOT NULL DEFAULT now(),
    CHECK (correct_count + incorrect_answered_count + unanswered_count = total_count)
);

CREATE TABLE diagnostic_results (
    attempt_id       uuid PRIMARY KEY REFERENCES attempt_results (attempt_id) ON DELETE RESTRICT,
    starting_stage   text NOT NULL CHECK (btrim(starting_stage) <> ''),
    weak_skills      jsonb NOT NULL CHECK (jsonb_typeof(weak_skills) = 'array'),
    scoring_version  text NOT NULL CHECK (btrim(scoring_version) <> '')
);
