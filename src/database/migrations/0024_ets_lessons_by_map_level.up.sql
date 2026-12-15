-- TASK-81: difficulty rises with the map level. Published ETS 2024 lessons that no admin has placed
-- yet are ranked per Part by the average difficulty of their questions (the 1-6 estimate from the
-- export) and spread over the published maps in level order (0021 Night City Lv 1, 0023 Lv 2-10):
-- with ten lessons per Part and ten maps, the easiest goes to Night City and the hardest to the
-- NEXUS Citadel. Each lesson goes to its map's training building for the same Part, so every skill is
-- reachable on every map. Databases without that content place nothing.
WITH maps AS (
    SELECT m.id, row_number() OVER (ORDER BY m.required_level, m.slug) AS map_rank, count(*) OVER () AS map_count
    FROM game_maps m
    WHERE m.status = 'published'
), ranked AS (
    SELECT l.id AS lesson_id, l.toeic_part,
        row_number() OVER (PARTITION BY l.toeic_part
            ORDER BY (SELECT avg(q.difficulty_level) FROM questions q WHERE q.lesson_id = l.id) NULLS LAST, l.slug) AS lesson_rank,
        count(*) OVER (PARTITION BY l.toeic_part) AS lesson_count
    FROM lessons l
    WHERE l.slug ~ '^ets2024-t[0-9]{2}-part-[1-7]$' AND l.status = 'published'
      AND NOT EXISTS (SELECT 1 FROM lesson_placements p WHERE p.lesson_id = l.id)
), targeted AS (
    SELECT r.lesson_id, loc.id AS location_id,
        row_number() OVER (PARTITION BY loc.id ORDER BY r.lesson_rank) AS position
    FROM ranked r
    JOIN maps m ON m.map_rank = (r.lesson_rank - 1) * m.map_count / r.lesson_count + 1
    JOIN LATERAL (
        SELECT loc.id FROM map_locations loc
        WHERE loc.map_id = m.id AND loc.kind = 'training' AND loc.status = 'published'
          AND loc.toeic_part = r.toeic_part
        ORDER BY loc.position, loc.id
        LIMIT 1
    ) loc ON true
)
INSERT INTO lesson_placements (location_id, lesson_id, position, required_level, status)
SELECT t.location_id, t.lesson_id,
    t.position + coalesce((SELECT max(p.position) FROM lesson_placements p WHERE p.location_id = t.location_id), 0),
    1, 'published'
FROM targeted t
ON CONFLICT (location_id, lesson_id) DO NOTHING;
