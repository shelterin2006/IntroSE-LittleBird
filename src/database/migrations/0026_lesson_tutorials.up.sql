-- Every map gig shows one tutorial in a shared five-section format on its briefing page.
-- A tutorial is a published teaching-only lesson; this table links it to the gig lesson it
-- explains. The migrate command seeds the tutorials and their links from
-- seeds/teaching_lessons/tutorial-*.json after migrations run.
CREATE TABLE lesson_tutorials (
    lesson_id          uuid PRIMARY KEY REFERENCES lessons (id) ON DELETE CASCADE,
    tutorial_lesson_id uuid NOT NULL UNIQUE REFERENCES lessons (id) ON DELETE CASCADE,
    CHECK (lesson_id <> tutorial_lesson_id)
);

-- The tutorials replace the Sprint 5 teaching-only guides (s5-*), which used an older
-- two-section format and were matched to gigs by test numbers in their titles. Archiving keeps
-- their rows and manifests; learners can no longer open them. The nine s5 lessons with practice
-- questions stay published.
UPDATE lessons l
SET status = 'archived', archived_at = now(), updated_at = now()
WHERE l.slug LIKE 's5-%' AND l.status = 'published'
  AND NOT EXISTS (SELECT 1 FROM questions q WHERE q.lesson_id = l.id);
