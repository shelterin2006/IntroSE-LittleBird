CREATE TABLE birdie_quota_state (
 scope text PRIMARY KEY,
 blocked_until timestamptz NOT NULL
);
CREATE TABLE birdie_quota_reservations (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 learner_id uuid NOT NULL,
 model text NOT NULL,
 reserved_at timestamptz NOT NULL,
 tokens integer NOT NULL CHECK (tokens > 0),
 settled boolean NOT NULL DEFAULT false
);
CREATE INDEX birdie_quota_window ON birdie_quota_reservations (reserved_at);
