-- Unified database v6, section 9 (ADR-03): QTI-inspired hybrid assessment storage.
-- Sections, Parts, groups and ordered items live in the versioned JSON document; the only relational
-- projection is assessment_question_refs, generated from the draft or published document so questions
-- used by any form cannot be deleted. One row per form version; published versions are immutable
-- (service rule), and a new version gets a new id under the same slug.

CREATE TABLE assessment_forms (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug             varchar(100) NOT NULL CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    title            varchar(200) NOT NULL CHECK (btrim(title) <> ''),
    version          integer NOT NULL CHECK (version > 0),
    kind             text NOT NULL CHECK (kind IN (
        'nexus_checkpoint', 'nexus_advanced', 'mock_partial', 'mock_full', 'zone_trial')),
    status           text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'archived')),
    required_level   smallint NOT NULL DEFAULT 1 CHECK (required_level BETWEEN 1 AND 10),
    created_by       uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    draft_definition jsonb CHECK (jsonb_typeof(draft_definition) = 'object'),
    created_at       timestamptz NOT NULL DEFAULT now(),
    published_at     timestamptz,
    UNIQUE (slug, version),
    -- A draft carries its editable definition; a published or archived form has none (the frozen
    -- document lives in assessment_manifests).
    CHECK ((status = 'draft' AND draft_definition IS NOT NULL AND published_at IS NULL)
        OR (status IN ('published', 'archived') AND draft_definition IS NULL AND published_at IS NOT NULL))
);

CREATE INDEX assessment_forms_created_by_idx ON assessment_forms (created_by);

CREATE TABLE assessment_manifests (
    form_id        uuid PRIMARY KEY REFERENCES assessment_forms (id) ON DELETE RESTRICT,
    schema_version integer NOT NULL CHECK (schema_version > 0),
    payload        jsonb NOT NULL CHECK (jsonb_typeof(payload) = 'object'),
    content_hash   varchar(200) NOT NULL CHECK (btrim(content_hash) <> ''),
    published_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE assessment_question_refs (
    form_id     uuid NOT NULL REFERENCES assessment_forms (id) ON DELETE CASCADE,
    question_id uuid NOT NULL REFERENCES questions (id) ON DELETE RESTRICT,
    PRIMARY KEY (form_id, question_id)
);

CREATE INDEX assessment_question_refs_question_idx ON assessment_question_refs (question_id);
