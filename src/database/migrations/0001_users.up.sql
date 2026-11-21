-- Shared baseline: minimal users table from docs/requirements/foundation-spec.md section 3.
-- Owned by FG01. Created early so content tables can reference users(id); FG01 extends it.
CREATE TABLE users (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email         varchar(254) NOT NULL UNIQUE CHECK (email = lower(btrim(email)) AND email <> ''),
    password_hash text NOT NULL,
    role          text NOT NULL DEFAULT 'learner' CHECK (role IN ('learner', 'admin')),
    status        text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled')),
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);
