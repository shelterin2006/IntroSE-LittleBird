-- Unified database v6, section 5: NEXUS checkpoints and Tower floors placed on map locations.
-- RESTRICT on both sides: an archived form stays referenced and unavailable for new starts instead of
-- being removed, and a location cannot disappear from under a placed assessment.

CREATE TABLE assessment_placements (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    location_id    uuid NOT NULL REFERENCES map_locations (id) ON DELETE RESTRICT,
    form_id        uuid NOT NULL REFERENCES assessment_forms (id) ON DELETE RESTRICT,
    position       integer NOT NULL CHECK (position > 0),
    required_level smallint NOT NULL DEFAULT 1 CHECK (required_level BETWEEN 1 AND 10),
    status         text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'archived')),
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (location_id, form_id),
    UNIQUE (location_id, position)
);

CREATE INDEX assessment_placements_form_idx ON assessment_placements (form_id);
