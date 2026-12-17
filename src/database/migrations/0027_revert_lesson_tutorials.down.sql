CREATE TABLE IF NOT EXISTS lesson_tutorials (
    lesson_id          uuid PRIMARY KEY REFERENCES lessons (id) ON DELETE CASCADE,
    tutorial_lesson_id uuid NOT NULL UNIQUE REFERENCES lessons (id) ON DELETE CASCADE,
    CHECK (lesson_id <> tutorial_lesson_id)
);

UPDATE lessons l
SET status = 'archived', archived_at = now(), updated_at = now()
WHERE l.slug LIKE 's5-%' AND l.status = 'published'
  AND NOT EXISTS (SELECT 1 FROM questions q WHERE q.lesson_id = l.id);
