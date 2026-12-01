-- Registry of static media files (audio, images) kept in object storage: Cloudflare R2 on servers,
-- the MEDIA_FIXTURES_DIR folder in local development. The database stores where each file lives and
-- what it is; the bytes stay in storage. question_media links a question to the files it uses, so a
-- shared Part 3/4 conversation audio is one asset linked to three questions.
-- Deleting a draft question removes only its links; files are never deleted through the database
-- (storage cleanup is a separate, reference-checked operation).

CREATE TABLE media_assets (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    storage       text NOT NULL CHECK (storage IN ('r2', 'local')),
    bucket        varchar(100) NOT NULL CHECK (btrim(bucket) <> ''),
    object_key    varchar(1024) NOT NULL CHECK (btrim(object_key) <> '' AND object_key !~ '^/'),
    public_url    varchar(2048) NOT NULL CHECK (btrim(public_url) <> ''),
    kind          text NOT NULL CHECK (kind IN ('audio', 'image')),
    mime_type     varchar(100) NOT NULL CHECK (mime_type ~ '^(audio|image)/[a-z0-9.+-]+$'),
    byte_size     bigint NOT NULL CHECK (byte_size > 0),
    sha256        char(64) NOT NULL CHECK (sha256 ~ '^[0-9a-f]{64}$'),
    duration_ms   integer CHECK (duration_ms > 0),
    width         integer CHECK (width > 0),
    height        integer CHECK (height > 0),
    source_ref    varchar(200) UNIQUE,
    review_status varchar(100),
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (storage, bucket, object_key),
    CHECK (split_part(mime_type, '/', 1) = CASE kind WHEN 'image' THEN 'image' ELSE 'audio' END),
    CHECK (kind = 'audio' OR duration_ms IS NULL),
    CHECK (kind = 'image' OR (width IS NULL AND height IS NULL)),
    CHECK ((width IS NULL) = (height IS NULL))
);

CREATE TABLE question_media (
    question_id    uuid NOT NULL REFERENCES questions (id) ON DELETE CASCADE,
    media_asset_id uuid NOT NULL REFERENCES media_assets (id) ON DELETE RESTRICT,
    role           text NOT NULL CHECK (role IN ('audio', 'photo', 'page')),
    position       integer NOT NULL CHECK (position > 0),
    PRIMARY KEY (question_id, media_asset_id),
    UNIQUE (question_id, position)
);

CREATE INDEX question_media_asset_idx ON question_media (media_asset_id);
