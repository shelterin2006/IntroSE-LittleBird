CREATE SCHEMA IF NOT EXISTS fg07_dev;

CREATE TABLE IF NOT EXISTS fg07_dev.quests (
    id text PRIMARY KEY CHECK (btrim(id) <> ''),
    title text NOT NULL CHECK (btrim(title) <> ''),
    position integer NOT NULL UNIQUE CHECK (position > 0)
);

CREATE TABLE IF NOT EXISTS fg07_dev.checkpoints (
    quest_id text NOT NULL REFERENCES fg07_dev.quests (id),
    id text NOT NULL CHECK (btrim(id) <> ''),
    title text NOT NULL CHECK (btrim(title) <> ''),
    position integer NOT NULL CHECK (position > 0),
    prerequisite_id text,
    prerequisite_position integer,
    lesson_id uuid NOT NULL REFERENCES public.lessons (id),
    rule_version integer NOT NULL CHECK (rule_version > 0),
    minimum_correct_percent integer NOT NULL CHECK (minimum_correct_percent BETWEEN 1 AND 100),
    replay_allowed boolean NOT NULL,
    PRIMARY KEY (quest_id, id),
    UNIQUE (quest_id, position),
    UNIQUE (quest_id, id, position),
    FOREIGN KEY (quest_id, prerequisite_id, prerequisite_position)
        REFERENCES fg07_dev.checkpoints (quest_id, id, position) MATCH SIMPLE,
    CHECK (
        (prerequisite_id IS NULL AND prerequisite_position IS NULL)
        OR (prerequisite_id IS NOT NULL AND prerequisite_position IS NOT NULL
            AND prerequisite_position < position)
    )
);

CREATE TABLE IF NOT EXISTS fg07_dev.learner_revisions (
    owner_id uuid PRIMARY KEY REFERENCES public.users (id) ON DELETE CASCADE,
    revision bigint NOT NULL DEFAULT 0 CHECK (revision BETWEEN 0 AND 9007199254740991)
);

CREATE TABLE IF NOT EXISTS fg07_dev.assignments (
    owner_id uuid NOT NULL REFERENCES fg07_dev.learner_revisions (owner_id) ON DELETE CASCADE,
    quest_id text NOT NULL REFERENCES fg07_dev.quests (id),
    PRIMARY KEY (owner_id, quest_id)
);

CREATE TABLE IF NOT EXISTS fg07_dev.activity_visibility (
    owner_id uuid NOT NULL,
    quest_id text NOT NULL,
    checkpoint_id text NOT NULL,
    published boolean NOT NULL,
    PRIMARY KEY (owner_id, quest_id, checkpoint_id),
    FOREIGN KEY (owner_id, quest_id) REFERENCES fg07_dev.assignments ON DELETE CASCADE,
    FOREIGN KEY (quest_id, checkpoint_id) REFERENCES fg07_dev.checkpoints
);

CREATE TABLE IF NOT EXISTS fg07_dev.bindings (
    attempt_id uuid PRIMARY KEY REFERENCES public.lesson_attempts (id) ON DELETE CASCADE,
    owner_id uuid NOT NULL,
    quest_id text NOT NULL,
    checkpoint_id text NOT NULL,
    lesson_id uuid NOT NULL REFERENCES public.lessons (id),
    action text NOT NULL CHECK (action IN ('start', 'replay')),
    rule_version integer NOT NULL CHECK (rule_version > 0),
    minimum_correct_percent integer NOT NULL CHECK (minimum_correct_percent BETWEEN 1 AND 100),
    active boolean NOT NULL DEFAULT true,
    FOREIGN KEY (owner_id, quest_id) REFERENCES fg07_dev.assignments ON DELETE RESTRICT,
    FOREIGN KEY (quest_id, checkpoint_id) REFERENCES fg07_dev.checkpoints,
    UNIQUE (owner_id, attempt_id)
);

CREATE UNIQUE INDEX IF NOT EXISTS one_active_binding
    ON fg07_dev.bindings (owner_id, quest_id, checkpoint_id) WHERE active;

CREATE TABLE IF NOT EXISTS fg07_dev.launch_operations (
    owner_id uuid NOT NULL,
    operation_id text NOT NULL CHECK (length(operation_id) BETWEEN 1 AND 128),
    attempt_id uuid NOT NULL,
    PRIMARY KEY (owner_id, operation_id),
    FOREIGN KEY (owner_id, attempt_id) REFERENCES fg07_dev.bindings (owner_id, attempt_id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS fg07_dev.intents (
    attempt_id uuid PRIMARY KEY REFERENCES fg07_dev.bindings ON DELETE CASCADE,
    recorded_order bigint GENERATED ALWAYS AS IDENTITY NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS fg07_dev.evaluations (
    attempt_id uuid PRIMARY KEY REFERENCES fg07_dev.intents ON DELETE CASCADE,
    result_id uuid NOT NULL REFERENCES public.attempt_results (attempt_id),
    qualified boolean NOT NULL,
    CHECK (attempt_id = result_id)
);

CREATE TABLE IF NOT EXISTS fg07_dev.outcome_rules (
    quest_id text NOT NULL,
    checkpoint_id text NOT NULL,
    kind text NOT NULL CHECK (kind IN ('reward', 'zone')),
    id text NOT NULL CHECK (btrim(id) <> ''),
    title text NOT NULL CHECK (btrim(title) <> ''),
    lock_reason text,
    delay_seconds integer NOT NULL CHECK (delay_seconds >= 0),
    PRIMARY KEY (kind, id),
    FOREIGN KEY (quest_id, checkpoint_id) REFERENCES fg07_dev.checkpoints,
    CHECK ((kind = 'reward' AND lock_reason IS NULL)
        OR (kind = 'zone' AND lock_reason IS NOT NULL AND btrim(lock_reason) <> ''))
);

CREATE TABLE IF NOT EXISTS fg07_dev.outcomes (
    owner_id uuid NOT NULL REFERENCES fg07_dev.learner_revisions ON DELETE CASCADE,
    kind text NOT NULL,
    id text NOT NULL,
    confirmed boolean NOT NULL DEFAULT false,
    due_at timestamptz NOT NULL,
    PRIMARY KEY (owner_id, kind, id),
    FOREIGN KEY (kind, id) REFERENCES fg07_dev.outcome_rules
);

CREATE INDEX IF NOT EXISTS pending_outcome_due
    ON fg07_dev.outcomes (due_at, owner_id, kind, id) WHERE NOT confirmed;
