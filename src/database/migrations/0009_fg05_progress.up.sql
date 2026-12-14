ALTER TABLE lessons ADD COLUMN completion_exp integer NOT NULL DEFAULT 10
    CHECK (completion_exp IN (10, 20, 30));

CREATE TABLE lesson_exp_awards (
    owner_id uuid NOT NULL,
    lesson_id uuid NOT NULL,
    attempt_id uuid NOT NULL UNIQUE REFERENCES attempt_results (attempt_id),
    amount integer NOT NULL CHECK (amount > 0),
    policy_version text NOT NULL,
    PRIMARY KEY (owner_id, lesson_id)
);

INSERT INTO lesson_exp_awards (owner_id, lesson_id, attempt_id, amount, policy_version)
SELECT DISTINCT ON (a.owner_id, a.target_id)
    a.owner_id, a.target_id, a.id, 10, 'fg05-v1'
FROM lesson_attempts a
JOIN attempt_results r ON r.attempt_id = a.id
WHERE a.kind = 'lesson' AND a.status = 'submitted'
ORDER BY a.owner_id, a.target_id, a.submitted_at, a.id;

CREATE INDEX lesson_attempts_history_idx
    ON lesson_attempts (owner_id, submitted_at DESC, id DESC)
    WHERE kind = 'lesson' AND status = 'submitted';
