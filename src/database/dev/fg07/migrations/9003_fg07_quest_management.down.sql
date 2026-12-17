DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM fg07_dev.quests WHERE status <> 'published') THEN
        RAISE EXCEPTION 'Downgrading FG07 would expose draft or archived quests';
    END IF;
END $$;

DROP SEQUENCE fg07_dev.quest_position;
ALTER TABLE fg07_dev.quests DROP COLUMN status, DROP COLUMN version;
