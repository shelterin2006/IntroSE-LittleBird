-- Reverts 0026_lesson_tutorials cleanly on databases where 0026 already ran:
-- archives seeded tutorial-ets2024-* lessons, restores the Sprint 5 teaching-only guides,
-- and drops the lesson_tutorials table.
UPDATE lessons l
SET status = 'archived', archived_at = now(), updated_at = now()
WHERE l.slug LIKE 'tutorial-ets2024-%' AND l.status = 'published';

UPDATE lessons l
SET status = 'published', archived_at = NULL, updated_at = now()
WHERE l.slug LIKE 's5-%' AND l.status = 'archived'
  AND NOT EXISTS (SELECT 1 FROM questions q WHERE q.lesson_id = l.id);

DROP TABLE IF EXISTS lesson_tutorials;
