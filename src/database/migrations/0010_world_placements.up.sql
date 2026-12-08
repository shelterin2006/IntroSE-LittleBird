-- Unified database v6, section 5: DB-driven maps, locations and lesson placements.
-- A lesson is not owned by a map; placements reference it with RESTRICT so moving or deleting a map
-- never removes content, and deleting a placed lesson fails until the placement is cleaned up.
-- Part equality between a training location and a placed lesson is checked by the placement service
-- (ADR-01: the placement stores no duplicate Part or skill).

CREATE TABLE game_maps (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug           varchar(100) NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    title          varchar(200) NOT NULL CHECK (btrim(title) <> ''),
    asset_key      varchar(200) NOT NULL CHECK (btrim(asset_key) <> ''),
    status         text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'archived')),
    required_level smallint NOT NULL DEFAULT 1 CHECK (required_level BETWEEN 1 AND 10),
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now()
);

-- kind: training = one TOEIC Part building; tower = NEXUS/Tower assessment floor; portal = map link.
CREATE TABLE map_locations (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    map_id         uuid NOT NULL REFERENCES game_maps (id) ON DELETE RESTRICT,
    slug           varchar(100) NOT NULL CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    title          varchar(200) NOT NULL CHECK (btrim(title) <> ''),
    kind           text NOT NULL CHECK (kind IN ('training', 'tower', 'portal', 'other')),
    toeic_part     smallint CHECK (toeic_part BETWEEN 1 AND 7),
    x              double precision NOT NULL CHECK (x > '-Infinity' AND x < 'Infinity'),
    y              double precision NOT NULL CHECK (y > '-Infinity' AND y < 'Infinity'),
    position       integer NOT NULL CHECK (position > 0),
    required_level smallint NOT NULL DEFAULT 1 CHECK (required_level BETWEEN 1 AND 10),
    status         text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'archived')),
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (map_id, slug),
    UNIQUE (map_id, position),
    CHECK (kind <> 'training' OR toeic_part IS NOT NULL)
);

CREATE INDEX map_locations_part_idx ON map_locations (toeic_part) WHERE toeic_part IS NOT NULL;

CREATE TABLE lesson_placements (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    location_id    uuid NOT NULL REFERENCES map_locations (id) ON DELETE RESTRICT,
    lesson_id      uuid NOT NULL REFERENCES lessons (id) ON DELETE RESTRICT,
    position       integer NOT NULL CHECK (position > 0),
    required_level smallint NOT NULL DEFAULT 1 CHECK (required_level BETWEEN 1 AND 10),
    status         text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'archived')),
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (location_id, lesson_id),
    UNIQUE (location_id, position)
);

CREATE INDEX lesson_placements_lesson_idx ON lesson_placements (lesson_id);
