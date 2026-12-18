ALTER TABLE fg07_dev.quests
    ADD COLUMN status text NOT NULL DEFAULT 'published' CHECK (status IN ('draft', 'published', 'archived')),
    ADD COLUMN version integer NOT NULL DEFAULT 1 CHECK (version > 0);

CREATE SEQUENCE fg07_dev.quest_position AS integer;
ALTER SEQUENCE fg07_dev.quest_position OWNED BY fg07_dev.quests.position;

-- Keep the first three positions available to the legacy sample bootstrap.
SELECT setval('fg07_dev.quest_position', greatest(3, coalesce(max(position), 0)))
FROM fg07_dev.quests;
