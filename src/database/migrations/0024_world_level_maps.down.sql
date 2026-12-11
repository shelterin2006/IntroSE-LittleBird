-- Fails (RESTRICT) while practice sets or assessments use the Lv 4/Lv 6 maps; such content must be
-- moved by its owner first. ETS 2024 placements in Night City made by the up migration are removed
-- too, which returns those lessons to the unplaced list.
DELETE FROM lesson_placements p
USING map_locations loc, game_maps m
WHERE p.location_id = loc.id AND loc.map_id = m.id
  AND (m.slug IN ('subway-undercity', 'data-vaults')
    OR (m.slug = 'night-city' AND p.lesson_id IN (
        SELECT id FROM lessons WHERE slug ~ '^ets2024-t[0-9]{2}-part-[1-7]$')));
DELETE FROM map_locations WHERE map_id IN (SELECT id FROM game_maps WHERE slug IN ('subway-undercity', 'data-vaults'));
DELETE FROM game_maps WHERE slug IN ('subway-undercity', 'data-vaults');
