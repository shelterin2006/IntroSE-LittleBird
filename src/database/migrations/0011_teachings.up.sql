-- Unified database v6, sections 6-7 (Option A, ADR-01, ADR-02).
-- A teaching is lesson-owned instructional content, like a question: it CASCADEs with its lesson and
-- has no Part, skill, status or version of its own. Classification is read through the views below.
-- Draft-only editing and publication into fg04_lesson_manifests are service rules (ADR-04).

CREATE TABLE teachings (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    lesson_id     uuid NOT NULL REFERENCES lessons (id) ON DELETE CASCADE,
    kind          text NOT NULL CHECK (kind IN ('grammar', 'vocabulary', 'tips_tricks', 'strategy', 'examples')),
    title         varchar(200) NOT NULL CHECK (btrim(title) <> ''),
    body_md       varchar(20000) NOT NULL DEFAULT '',
    display_phase text NOT NULL DEFAULT 'before' CHECK (display_phase IN ('before', 'after', 'both')),
    position      integer NOT NULL CHECK (position > 0),
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (lesson_id, position)
);

CREATE VIEW question_classification AS
SELECT q.id AS question_id, q.lesson_id, l.toeic_part, l.skill
FROM questions q
JOIN lessons l ON l.id = q.lesson_id;

CREATE VIEW teaching_classification AS
SELECT t.id AS teaching_id, t.lesson_id, t.kind, t.title, t.display_phase,
       l.toeic_part, l.skill, l.status AS lesson_status
FROM teachings t
JOIN lessons l ON l.id = t.lesson_id;
