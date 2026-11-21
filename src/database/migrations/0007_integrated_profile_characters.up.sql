-- Approved, immutable character images used by the integrated FG01-FG04 client.
-- Large lesson media remains outside this table under FG02/FG04 media policy.
CREATE TABLE character_assets (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    stable_key    varchar(80) NOT NULL CHECK (stable_key ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    version       integer NOT NULL CHECK (version > 0),
    display_name  varchar(80) NOT NULL CHECK (char_length(btrim(display_name)) BETWEEN 1 AND 80),
    mime_type     text NOT NULL CHECK (mime_type IN ('image/png', 'image/webp')),
    width         integer NOT NULL CHECK (width BETWEEN 1 AND 512),
    height        integer NOT NULL CHECK (height BETWEEN 1 AND 512),
    byte_length   integer NOT NULL CHECK (byte_length BETWEEN 1 AND 262144),
    sha256        bytea NOT NULL UNIQUE CHECK (octet_length(sha256) = 32),
    image_data    bytea NOT NULL,
    alt_text      varchar(160) NOT NULL CHECK (char_length(btrim(alt_text)) BETWEEN 1 AND 160),
    provenance    text NOT NULL CHECK (btrim(provenance) <> ''),
    status        text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'retired')),
    created_by    uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    retired_at    timestamptz,
    UNIQUE (stable_key, version),
    CHECK (byte_length = octet_length(image_data)),
    CHECK ((status = 'active' AND retired_at IS NULL)
        OR (status = 'retired' AND retired_at IS NOT NULL))
);

ALTER TABLE profiles
    ADD COLUMN avatar_asset_id uuid REFERENCES character_assets (id) ON DELETE RESTRICT,
    ADD COLUMN version integer NOT NULL DEFAULT 1 CHECK (version > 0);

-- Migration 0006 accepted client-calculated diagnostic snapshots. Keep those columns temporarily
-- for audit/backfill compatibility, but new onboarding writes no longer use or expose them.
ALTER TABLE onboarding
    ALTER COLUMN current_level SET DEFAULT 'unverified_legacy',
    ALTER COLUMN evaluated_band SET DEFAULT 'unverified_legacy',
    ALTER COLUMN diagnostic_correct_count SET DEFAULT 0,
    ALTER COLUMN diagnostic_total_count SET DEFAULT 0,
    ALTER COLUMN diagnostic_skipped_count SET DEFAULT 0,
    ALTER COLUMN listening_correct_count SET DEFAULT 0,
    ALTER COLUMN listening_total_count SET DEFAULT 0,
    ALTER COLUMN reading_correct_count SET DEFAULT 0,
    ALTER COLUMN reading_total_count SET DEFAULT 0;

CREATE INDEX character_assets_active_catalog_idx
    ON character_assets (stable_key, version DESC) WHERE status = 'active';
