-- TASK-81: two more level-gated maps after Night City (Lv 1-3): Subway Undercity opens at Lv 4 and
-- Data Vaults at Lv 6. Each map has one training building per TOEIC Part (1-7), so every skill is
-- reachable on every map. Slugs and ids match the world catalogue proposed in PR #38 (TASK-90), so
-- its later seed keeps these rows instead of duplicating them.
INSERT INTO game_maps (id, slug, title, asset_key, status, required_level)
VALUES
    ('72000000-0000-4000-8000-000000000004', 'subway-undercity', 'Subway Undercity', 'subway-undercity', 'published', 4),
    ('72000000-0000-4000-8000-000000000006', 'data-vaults', 'Data Vaults', 'data-vaults', 'published', 6)
ON CONFLICT (slug) DO NOTHING;

INSERT INTO map_locations (id, map_id, slug, title, kind, toeic_part, x, y, position, required_level, status)
SELECT data.id, map.id, data.slug, data.title, 'training', data.part, data.x, data.y, data.part, 1, 'published'
FROM game_maps map
CROSS JOIN (VALUES
    ('subway-undercity', '72000000-0000-4000-8000-000000000041'::uuid, 'turnstile-cam', 'Turnstile Cam', 1, 2.0, 2.0),
    ('subway-undercity', '72000000-0000-4000-8000-000000000042'::uuid, 'ticket-kiosk', 'Ticket Kiosk', 2, 8.0, 2.0),
    ('subway-undercity', '72000000-0000-4000-8000-000000000043'::uuid, 'platform-relay', 'Platform Relay', 3, 14.0, 2.0),
    ('subway-undercity', '72000000-0000-4000-8000-000000000044'::uuid, 'line-announce', 'Line Announce', 4, 20.0, 2.0),
    ('subway-undercity', '72000000-0000-4000-8000-000000000045'::uuid, 'transit-signage', 'Transit Signage', 5, 3.0, 10.0),
    ('subway-undercity', '72000000-0000-4000-8000-000000000046'::uuid, 'metro-bulletins', 'Metro Bulletins', 6, 11.0, 10.0),
    ('subway-undercity', '72000000-0000-4000-8000-000000000047'::uuid, 'route-archives', 'Route Archives', 7, 19.0, 10.0),
    ('data-vaults', '72000000-0000-4000-8000-000000000061'::uuid, 'optic-bay', 'Optic Bay', 1, 2.0, 2.0),
    ('data-vaults', '72000000-0000-4000-8000-000000000062'::uuid, 'echo-node', 'Echo Node', 2, 10.0, 2.0),
    ('data-vaults', '72000000-0000-4000-8000-000000000063'::uuid, 'relay-rack', 'Relay Rack', 3, 18.0, 2.0),
    ('data-vaults', '72000000-0000-4000-8000-000000000064'::uuid, 'cold-storage', 'Cold Storage', 4, 6.0, 7.0),
    ('data-vaults', '72000000-0000-4000-8000-000000000065'::uuid, 'cipher-desk', 'Cipher Desk', 5, 16.0, 7.0),
    ('data-vaults', '72000000-0000-4000-8000-000000000066'::uuid, 'index-vault', 'Index Vault', 6, 4.0, 11.0),
    ('data-vaults', '72000000-0000-4000-8000-000000000067'::uuid, 'core-archive', 'Core Archive', 7, 19.0, 11.0)
) AS data(map_slug, id, slug, title, part, x, y)
WHERE map.slug = data.map_slug
  AND NOT EXISTS (SELECT 1 FROM map_locations existing WHERE existing.map_id = map.id AND existing.slug = data.slug)
  AND NOT EXISTS (
      SELECT 1 FROM map_locations existing
      WHERE existing.map_id = map.id AND existing.kind = 'training' AND existing.status = 'published'
        AND existing.toeic_part = data.part
  );

-- Difficulty rises with the map level. Published ETS 2024 lessons that no admin has placed yet are
-- ranked per Part by the average difficulty of their questions (1-6 estimate from the export) and
-- split into three equal bands: easiest band in Night City, middle band in Subway Undercity,
-- hardest band in Data Vaults. Databases without that content place nothing.
WITH ranked AS (
    SELECT l.id AS lesson_id, l.toeic_part,
        ntile(3) OVER (PARTITION BY l.toeic_part
            ORDER BY (SELECT avg(q.difficulty_level) FROM questions q WHERE q.lesson_id = l.id) NULLS LAST, l.slug) AS band
    FROM lessons l
    WHERE l.slug ~ '^ets2024-t[0-9]{2}-part-[1-7]$' AND l.status = 'published'
      AND NOT EXISTS (SELECT 1 FROM lesson_placements p WHERE p.lesson_id = l.id)
), targeted AS (
    SELECT r.lesson_id, loc.id AS location_id,
        row_number() OVER (PARTITION BY loc.id ORDER BY r.band, r.lesson_id) AS position
    FROM ranked r
    JOIN game_maps m ON m.slug = (ARRAY['night-city', 'subway-undercity', 'data-vaults'])[r.band]
    JOIN map_locations loc ON loc.map_id = m.id AND loc.kind = 'training' AND loc.status = 'published'
        AND loc.toeic_part = r.toeic_part
)
INSERT INTO lesson_placements (location_id, lesson_id, position, required_level, status)
SELECT t.location_id, t.lesson_id,
    t.position + coalesce((SELECT max(p.position) FROM lesson_placements p WHERE p.location_id = t.location_id), 0),
    1, 'published'
FROM targeted t
ON CONFLICT (location_id, lesson_id) DO NOTHING;

DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM (VALUES ('night-city'), ('subway-undercity'), ('data-vaults')) AS expected(slug)
        LEFT JOIN game_maps m ON m.slug = expected.slug AND m.status = 'published'
        LEFT JOIN map_locations loc ON loc.map_id = m.id AND loc.kind = 'training' AND loc.status = 'published'
        GROUP BY expected.slug, m.id
        HAVING m.id IS NULL OR count(DISTINCT loc.toeic_part) <> 7
    ) THEN
        RAISE EXCEPTION 'Every level map must cover all seven published training Parts';
    END IF;
END $$;
