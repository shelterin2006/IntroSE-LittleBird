-- Shared registration baseline. FG03 owns subsequent profile extensions and APIs.
-- Use a new migration so databases which already applied 0002_sessions are upgraded too.
CREATE TABLE profiles (
    user_id      uuid PRIMARY KEY REFERENCES users (id),
    display_name varchar(80) NOT NULL CHECK (char_length(btrim(display_name)) BETWEEN 1 AND 80),
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);
