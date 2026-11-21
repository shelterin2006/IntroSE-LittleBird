-- FG02 content schema (src/specs/002-fg02-content-management/data-model.md).
-- Number 0002 is reserved for FG01/FG03 sessions, profiles and onboarding.
-- Tables that reference questions (diagnostic_questions, attempt_items, attempt_answers) MUST use
-- ON DELETE RESTRICT so referenced content cannot be deleted; the service maps that violation to 409.

CREATE TABLE lessons (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug         varchar(100) NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    title        varchar(200) NOT NULL CHECK (btrim(title) <> ''),
    description  varchar(4000) NOT NULL DEFAULT '',
    toeic_part   smallint NOT NULL CHECK (toeic_part BETWEEN 1 AND 7),
    skill        text NOT NULL CHECK (skill IN ('listening', 'reading')),
    status       text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'archived')),
    version      integer NOT NULL DEFAULT 1 CHECK (version > 0),
    created_by   uuid NOT NULL REFERENCES users (id),
    published_at timestamptz,
    archived_at  timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX lessons_status_part_idx ON lessons (status, toeic_part);
CREATE INDEX lessons_created_by_idx ON lessons (created_by);
CREATE INDEX lessons_list_order_idx ON lessons (created_at, id);

CREATE TABLE questions (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    lesson_id   uuid NOT NULL REFERENCES lessons (id) ON DELETE CASCADE,
    prompt      varchar(20000) NOT NULL CHECK (btrim(prompt) <> ''),
    type        text NOT NULL DEFAULT 'single_choice' CHECK (type = 'single_choice'),
    position    integer NOT NULL CHECK (position >= 1),
    passage     varchar(20000),
    audio_url   varchar(2048),
    explanation varchar(10000) NOT NULL CHECK (btrim(explanation) <> ''),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (lesson_id, position)
);

CREATE TABLE question_options (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    question_id uuid NOT NULL REFERENCES questions (id) ON DELETE CASCADE,
    label       char(1) NOT NULL CHECK (label IN ('A', 'B', 'C', 'D')),
    text        varchar(2000) NOT NULL CHECK (btrim(text) <> ''),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (question_id, label),
    UNIQUE (question_id, id)
);

CREATE TABLE answer_keys (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    question_id       uuid NOT NULL UNIQUE REFERENCES questions (id) ON DELETE CASCADE,
    correct_option_id uuid NOT NULL,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (question_id, correct_option_id)
        REFERENCES question_options (question_id, id) ON DELETE CASCADE
);
