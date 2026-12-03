-- Player level unlocks maps, never individual training zones.
CREATE TABLE learner_map_unlocks (
    owner_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    map_id uuid NOT NULL REFERENCES game_maps(id) ON DELETE CASCADE,
    unlocked_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (owner_id, map_id)
);

CREATE INDEX learner_map_unlocks_map_idx ON learner_map_unlocks(map_id);

-- The only shipped map is open to all learners. Keep existing published
-- records when upgrading databases that already loaded a world catalogue.
INSERT INTO game_maps (id,slug,title,asset_key,status,required_level)
VALUES ('72000000-0000-4000-8000-000000000001','night-city','Night City','night-city','published',1)
ON CONFLICT (slug) DO UPDATE SET required_level=1, status='published';

INSERT INTO map_locations (id,map_id,slug,title,kind,toeic_part,x,y,position,required_level,status)
SELECT data.id, map.id, data.slug, data.title, 'training', data.part, data.x, data.y,
    CASE WHEN EXISTS (SELECT 1 FROM map_locations existing WHERE existing.map_id=map.id AND existing.position=data.part)
         THEN greatest(7,(SELECT coalesce(max(position),0) FROM map_locations WHERE map_id=map.id)) + data.part
         ELSE data.part END, 1, 'published'
FROM game_maps map
CROSS JOIN (VALUES
    ('72000000-0000-4000-8000-000000000011'::uuid,'night-market','Night Market',1,2.0,3.0),
    ('72000000-0000-4000-8000-000000000012'::uuid,'pixel-alley','Pixel Alley',2,6.0,3.0),
    ('72000000-0000-4000-8000-000000000013'::uuid,'dispatch-hub','Dispatch Hub',3,5.0,9.0),
    ('72000000-0000-4000-8000-000000000014'::uuid,'data-archive','Data Archive',4,13.0,9.0),
    ('72000000-0000-4000-8000-000000000015'::uuid,'net-cafe','Net Café',5,17.0,9.0),
    ('72000000-0000-4000-8000-000000000016'::uuid,'corpo-plaza','Corpo Plaza',6,12.0,3.0),
    ('72000000-0000-4000-8000-000000000017'::uuid,'media-tower','Media Tower',7,17.0,3.0)
) AS data(id,slug,title,part,x,y)
WHERE map.slug='night-city' AND NOT EXISTS (
    SELECT 1 FROM map_locations existing WHERE existing.map_id=map.id AND existing.slug=data.slug
)
AND NOT EXISTS (
    SELECT 1 FROM map_locations existing WHERE existing.map_id=map.id
        AND existing.kind='training' AND existing.status='published' AND existing.toeic_part=data.part
);

-- Never report a successful upgrade that leaves Night City partly inaccessible.
-- A conflicting legacy slug must be resolved by a content owner, not silently
-- repurposed or deleted by this migration.
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM game_maps m LEFT JOIN map_locations loc
            ON loc.map_id=m.id AND loc.kind='training' AND loc.status='published'
        WHERE m.slug='night-city'
        GROUP BY m.id
        HAVING count(loc.id) <> 7 OR count(DISTINCT loc.toeic_part) <> 7
    ) THEN
        RAISE EXCEPTION 'Night City must have exactly seven published training Parts';
    END IF;
END $$;
