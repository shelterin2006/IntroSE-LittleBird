-- An earlier FG08 development build installed the same schema under version 0018.
-- Preserve reservations and cooldowns when that database upgrades.
CREATE TABLE IF NOT EXISTS birdie_quota_state (
 scope text PRIMARY KEY,
 blocked_until timestamptz NOT NULL
);
CREATE TABLE IF NOT EXISTS birdie_quota_reservations (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 learner_id uuid NOT NULL,
 model text NOT NULL,
 reserved_at timestamptz NOT NULL,
 tokens integer NOT NULL CHECK (tokens > 0),
 settled boolean NOT NULL DEFAULT false
);
CREATE INDEX IF NOT EXISTS birdie_quota_window ON birdie_quota_reservations (reserved_at);
