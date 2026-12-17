-- Bilingual learner content translations (TASK-95).
-- Stores optional English ('en') and Vietnamese ('vi') overrides for lessons, teachings,
-- and question explanations without altering canonical FG02/FG04 schemas or manifests.

CREATE TABLE content_translations (
    entity_type text NOT NULL CHECK (entity_type IN ('lesson', 'teaching', 'question')),
    entity_id   uuid NOT NULL,
    lang        text NOT NULL CHECK (lang IN ('en', 'vi')),
    title       text,
    body        text,
    updated_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (entity_type, entity_id, lang)
);

CREATE INDEX idx_content_translations_lookup
    ON content_translations (entity_type, lang, entity_id);
