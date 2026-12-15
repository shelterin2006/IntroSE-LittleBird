-- Returns the ETS 2024 lessons to the unplaced list. Placements an admin made for these lessons
-- cannot be told apart from the seed and are removed too; RESTRICT keeps any placement that a
-- practice set still references.
DELETE FROM lesson_placements p
USING lessons l
WHERE p.lesson_id = l.id AND l.slug ~ '^ets2024-t[0-9]{2}-part-[1-7]$';
