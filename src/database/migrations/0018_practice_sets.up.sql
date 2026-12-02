CREATE TABLE practice_map_policies (
    map_id uuid NOT NULL REFERENCES game_maps (id) ON DELETE RESTRICT,
    version integer NOT NULL CHECK (version > 0),
    alpha_hundredths integer NOT NULL CHECK (alpha_hundredths BETWEEN 1 AND 100000),
    active boolean NOT NULL DEFAULT false,
    PRIMARY KEY (map_id, version)
);

CREATE UNIQUE INDEX practice_map_policies_active_idx ON practice_map_policies (map_id) WHERE active;

CREATE TABLE practice_set_blueprints (
    id uuid NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    location_id uuid NOT NULL REFERENCES map_locations (id) ON DELETE RESTRICT,
    target_level smallint NOT NULL CHECK (target_level BETWEEN 1 AND 10),
    set_key varchar(100) NOT NULL CHECK (set_key ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    version integer NOT NULL CHECK (version > 0),
    title varchar(200) NOT NULL CHECK (btrim(title) <> ''),
    knowledge_tags text[] NOT NULL CHECK (cardinality(knowledge_tags) > 0),
    min_items smallint NOT NULL CHECK (min_items BETWEEN 1 AND 200),
    max_items smallint NOT NULL CHECK (max_items BETWEEN min_items AND 200),
    active boolean NOT NULL DEFAULT false,
    PRIMARY KEY (location_id, target_level, set_key, version)
);

CREATE UNIQUE INDEX practice_set_blueprints_active_idx
    ON practice_set_blueprints (location_id, target_level, set_key) WHERE active;

-- Bank approval attaches to an exact source manifest and group, including for
-- practice with no audio or reading resource on which to record provenance.
CREATE TABLE practice_bank_groups (
    lesson_id uuid NOT NULL REFERENCES lessons (id) ON DELETE RESTRICT,
    content_version integer NOT NULL CHECK (content_version > 0),
    group_id text NOT NULL CHECK (btrim(group_id) <> ''),
    group_version integer NOT NULL CHECK (group_version > 0),
    review_ref text NOT NULL CHECK (btrim(review_ref) <> ''),
    rights_basis text NOT NULL CHECK (btrim(rights_basis) <> ''),
    active boolean NOT NULL DEFAULT true,
    PRIMARY KEY (lesson_id, content_version, group_id, group_version)
);

CREATE TABLE practice_set_series (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    location_id uuid NOT NULL REFERENCES map_locations (id) ON DELETE RESTRICT,
    target_level smallint NOT NULL CHECK (target_level BETWEEN 1 AND 10),
    set_key varchar(100) NOT NULL CHECK (set_key ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    lesson_id uuid UNIQUE REFERENCES lessons (id) ON DELETE RESTRICT,
    placement_id uuid UNIQUE REFERENCES lesson_placements (id) ON DELETE RESTRICT,
    UNIQUE (location_id, target_level, set_key),
    CHECK ((lesson_id IS NULL) = (placement_id IS NULL))
);

CREATE TABLE practice_set_revisions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    series_id uuid NOT NULL REFERENCES practice_set_series (id) ON DELETE RESTRICT,
    revision integer NOT NULL CHECK (revision > 0),
    status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'archived')),
    created_by uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    idempotency_key varchar(128) CHECK (btrim(idempotency_key) <> ''),
    blueprint_id uuid NOT NULL REFERENCES practice_set_blueprints (id) ON DELETE RESTRICT,
    map_id uuid NOT NULL,
    policy_version integer NOT NULL,
    alpha_hundredths integer NOT NULL CHECK (alpha_hundredths BETWEEN 1 AND 100000),
    item_count smallint NOT NULL CHECK (item_count BETWEEN 1 AND 200),
    difficulty_hundredths integer NOT NULL CHECK (difficulty_hundredths BETWEEN 1 AND 120000000),
    groups jsonb NOT NULL CHECK (jsonb_typeof(groups) = 'array' AND groups <> '[]'::jsonb),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (series_id, revision),
    UNIQUE (created_by, idempotency_key),
    FOREIGN KEY (map_id, policy_version) REFERENCES practice_map_policies (map_id, version) ON DELETE RESTRICT
);

CREATE UNIQUE INDEX practice_set_revisions_published_idx ON practice_set_revisions (series_id) WHERE status = 'published';

CREATE TABLE practice_set_members (
    revision_id uuid NOT NULL REFERENCES practice_set_revisions (id) ON DELETE CASCADE,
    question_id uuid NOT NULL REFERENCES questions (id) ON DELETE RESTRICT,
    question_version integer NOT NULL CHECK (question_version > 0),
    position smallint NOT NULL CHECK (position BETWEEN 1 AND 200),
    difficulty_level smallint NOT NULL CHECK (difficulty_level BETWEEN 1 AND 6),
    PRIMARY KEY (revision_id, question_id),
    UNIQUE (revision_id, position)
);

CREATE INDEX practice_set_members_question_idx ON practice_set_members (question_id);
