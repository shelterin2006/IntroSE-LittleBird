UPDATE lessons l
SET status = 'archived', archived_at = now(), updated_at = now()
WHERE l.id IN (SELECT tutorial_lesson_id FROM lesson_tutorials)
  AND l.status = 'published';

UPDATE lessons l
SET status = 'published', archived_at = NULL, updated_at = now()
WHERE l.slug LIKE 's5-%' AND l.status = 'archived'
  AND NOT EXISTS (SELECT 1 FROM questions q WHERE q.lesson_id = l.id);

DROP TABLE lesson_tutorials;
