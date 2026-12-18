DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM fg07_dev.bindings WHERE abandoned_at IS NOT NULL) THEN
        RAISE EXCEPTION 'Downgrading FG07 would reopen abandoned quest attempts';
    END IF;
END $$;

ALTER TABLE fg07_dev.bindings DROP CONSTRAINT quest_abandoned_binding_inactive, DROP COLUMN abandoned_at;
