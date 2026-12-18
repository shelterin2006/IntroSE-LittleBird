ALTER TABLE fg07_dev.bindings
    ADD COLUMN abandoned_at timestamptz,
    ADD CONSTRAINT quest_abandoned_binding_inactive CHECK (abandoned_at IS NULL OR NOT active);
