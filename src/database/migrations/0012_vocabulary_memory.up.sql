-- Unified database v6, section 8: canonical vocabulary, teaching links, source contexts and the
-- learner Memory Chip. Deleting a draft lesson/question/teaching never removes words, cards or review
-- history: teaching links CASCADE with the teaching, context sources are SET NULL and keep snapshots.
-- The SRS algorithm is open; scheduler_version records which approved algorithm produced each review.

CREATE TABLE vocabulary_entries (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    lemma            varchar(200) NOT NULL CHECK (btrim(lemma) <> ''),
    normalized_lemma varchar(200) NOT NULL
        CHECK (btrim(normalized_lemma) <> '' AND normalized_lemma = lower(btrim(normalized_lemma))),
    part_of_speech   varchar(50) NOT NULL CHECK (btrim(part_of_speech) <> ''),
    sense_key        varchar(100) NOT NULL DEFAULT '',
    meaning_vi       varchar(2000) NOT NULL DEFAULT '',
    definition_en    varchar(2000) NOT NULL DEFAULT '',
    ipa              varchar(200) NOT NULL DEFAULT '',
    example_en       varchar(2000) NOT NULL DEFAULT '',
    example_vi       varchar(2000) NOT NULL DEFAULT '',
    audio_url        varchar(2048),
    status           text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'archived')),
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    UNIQUE (normalized_lemma, part_of_speech, sense_key),
    -- A published sense must carry a meaning for learners.
    CHECK (status = 'draft' OR btrim(meaning_vi) <> '')
);

CREATE TABLE teaching_vocabulary (
    teaching_id   uuid NOT NULL REFERENCES teachings (id) ON DELETE CASCADE,
    vocabulary_id uuid NOT NULL REFERENCES vocabulary_entries (id) ON DELETE RESTRICT,
    position      integer NOT NULL CHECK (position > 0),
    PRIMARY KEY (teaching_id, vocabulary_id),
    UNIQUE (teaching_id, position)
);

CREATE INDEX teaching_vocabulary_vocabulary_idx ON teaching_vocabulary (vocabulary_id);

-- No CHECK requires a live source FK: that would block the SET NULL on source deletion.
CREATE TABLE vocabulary_contexts (
    id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    vocabulary_id         uuid NOT NULL REFERENCES vocabulary_entries (id) ON DELETE RESTRICT,
    lesson_id             uuid REFERENCES lessons (id) ON DELETE SET NULL,
    question_id           uuid REFERENCES questions (id) ON DELETE SET NULL,
    teaching_id           uuid REFERENCES teachings (id) ON DELETE SET NULL,
    source_type           text NOT NULL CHECK (source_type IN ('lesson', 'question', 'teaching')),
    context_text          varchar(4000) NOT NULL CHECK (btrim(context_text) <> ''),
    source_title_snapshot varchar(200) NOT NULL CHECK (btrim(source_title_snapshot) <> ''),
    source_part_snapshot  smallint NOT NULL CHECK (source_part_snapshot BETWEEN 1 AND 7),
    created_at            timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX vocabulary_contexts_vocabulary_idx ON vocabulary_contexts (vocabulary_id);
CREATE INDEX vocabulary_contexts_lesson_idx ON vocabulary_contexts (lesson_id) WHERE lesson_id IS NOT NULL;
CREATE INDEX vocabulary_contexts_question_idx ON vocabulary_contexts (question_id) WHERE question_id IS NOT NULL;
CREATE INDEX vocabulary_contexts_teaching_idx ON vocabulary_contexts (teaching_id) WHERE teaching_id IS NOT NULL;

-- One Memory Card per learner per word sense; saving twice is idempotent through the primary key.
CREATE TABLE learner_vocabulary (
    user_id          uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    vocabulary_id    uuid NOT NULL REFERENCES vocabulary_entries (id) ON DELETE RESTRICT,
    state            text NOT NULL DEFAULT 'new' CHECK (state IN ('new', 'learning', 'review', 'mastered')),
    ease_factor      numeric(4, 2) NOT NULL DEFAULT 2.50 CHECK (ease_factor > 0),
    interval_days    integer NOT NULL DEFAULT 0 CHECK (interval_days >= 0),
    repetitions      integer NOT NULL DEFAULT 0 CHECK (repetitions >= 0),
    lapses           integer NOT NULL DEFAULT 0 CHECK (lapses >= 0),
    due_at           timestamptz NOT NULL DEFAULT now(),
    last_reviewed_at timestamptz,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, vocabulary_id)
);

CREATE INDEX learner_vocabulary_due_idx ON learner_vocabulary (user_id, due_at);
CREATE INDEX learner_vocabulary_vocabulary_idx ON learner_vocabulary (vocabulary_id);

-- Append-only review log. id is the client-supplied idempotency key: a retried review conflicts on
-- the primary key instead of updating the card twice.
CREATE TABLE vocabulary_review_events (
    id                     uuid PRIMARY KEY,
    user_id                uuid NOT NULL,
    vocabulary_id          uuid NOT NULL,
    rating                 text NOT NULL CHECK (rating IN ('again', 'hard', 'good', 'easy')),
    previous_due_at        timestamptz NOT NULL,
    next_due_at            timestamptz NOT NULL,
    previous_interval_days integer NOT NULL CHECK (previous_interval_days >= 0),
    next_interval_days     integer NOT NULL CHECK (next_interval_days >= 0),
    scheduler_version      varchar(100) NOT NULL CHECK (btrim(scheduler_version) <> ''),
    reviewed_at            timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (user_id, vocabulary_id)
        REFERENCES learner_vocabulary (user_id, vocabulary_id) ON DELETE RESTRICT
);

CREATE INDEX vocabulary_review_events_card_idx
    ON vocabulary_review_events (user_id, vocabulary_id, reviewed_at);
