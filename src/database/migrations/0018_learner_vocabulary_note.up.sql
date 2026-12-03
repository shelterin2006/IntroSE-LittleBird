-- FG09 UC-VOC-01: store a learner's personal note alongside their Memory Chip card without
-- modifying existing SRS columns (state, ease_factor, interval_days, repetitions, lapses, due_at).
ALTER TABLE learner_vocabulary
    ADD COLUMN IF NOT EXISTS note text NOT NULL DEFAULT '';
