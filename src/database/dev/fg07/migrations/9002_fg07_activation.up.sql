CREATE TABLE fg07_dev.activation_rules (
    quest_id text PRIMARY KEY REFERENCES fg07_dev.quests (id),
    prerequisite_lesson_id uuid NOT NULL REFERENCES public.lessons (id),
    minimum_correct_percent integer NOT NULL CHECK (minimum_correct_percent BETWEEN 0 AND 100)
);
