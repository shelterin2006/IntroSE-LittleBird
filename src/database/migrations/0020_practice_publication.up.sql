ALTER TABLE practice_set_revisions
    ADD COLUMN reviewed_by uuid REFERENCES users (id) ON DELETE RESTRICT,
    ADD COLUMN reviewed_at timestamptz,
    ADD COLUMN published_payload jsonb,
    ADD COLUMN source_digests jsonb NOT NULL DEFAULT '{}',
    ADD CONSTRAINT practice_set_revisions_review_check CHECK ((reviewed_by IS NULL) = (reviewed_at IS NULL)),
    ADD CONSTRAINT practice_set_revisions_source_digests_check CHECK (jsonb_typeof(source_digests) = 'object');
