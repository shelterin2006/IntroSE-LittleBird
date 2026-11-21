-- Development/test fixtures for FG02. Never run against Production.
-- Idempotent: fixed UUIDs with ON CONFLICT DO NOTHING.
-- All question text is original sample content written for this project (no ETS material).
-- Fixture users have an unusable password hash and exist only for the development principal.

BEGIN;

INSERT INTO users (id, email, password_hash, role) VALUES
    ('00000000-0000-4000-8000-0000000000a1', 'dev-admin@littlebird.invalid', '!fixture-no-login', 'admin'),
    ('00000000-0000-4000-8000-0000000000b1', 'dev-learner@littlebird.invalid', '!fixture-no-login', 'learner')
ON CONFLICT DO NOTHING;

-- Reading Part 5 sample: published so FG04 can deliver it immediately.
INSERT INTO lessons (id, slug, title, description, toeic_part, skill, status, version, created_by, published_at) VALUES
    ('10000000-0000-4000-8000-000000000005', 'reading-part5-sample', 'Part 5 sample: grammar in context',
     'Three original incomplete-sentence questions for the Foundation journey.', 5, 'reading', 'published', 1,
     '00000000-0000-4000-8000-0000000000a1', now())
ON CONFLICT DO NOTHING;

INSERT INTO questions (id, lesson_id, prompt, position, explanation) VALUES
    ('20000000-0000-4000-8000-000000000501', '10000000-0000-4000-8000-000000000005',
     'The marketing team will ______ the new campaign next Monday.', 1,
     'After the modal verb "will", English uses the base form of the verb: "will launch".'),
    ('20000000-0000-4000-8000-000000000502', '10000000-0000-4000-8000-000000000005',
     'Ms. Tanaka has worked at the company ______ 2019.', 2,
     'The present perfect with a starting point in time takes "since": "since 2019". "For" is used with a length of time.'),
    ('20000000-0000-4000-8000-000000000503', '10000000-0000-4000-8000-000000000005',
     'Employees must wear their identification badges ______ in the building.', 3,
     '"While" can introduce a shortened clause ("while [they are] in the building"). "During" needs a noun, not "in".')
ON CONFLICT DO NOTHING;

INSERT INTO question_options (id, question_id, label, text) VALUES
    ('30000000-0000-4000-8000-000000050101', '20000000-0000-4000-8000-000000000501', 'A', 'launch'),
    ('30000000-0000-4000-8000-000000050102', '20000000-0000-4000-8000-000000000501', 'B', 'launches'),
    ('30000000-0000-4000-8000-000000050103', '20000000-0000-4000-8000-000000000501', 'C', 'launching'),
    ('30000000-0000-4000-8000-000000050104', '20000000-0000-4000-8000-000000000501', 'D', 'launched'),
    ('30000000-0000-4000-8000-000000050201', '20000000-0000-4000-8000-000000000502', 'A', 'for'),
    ('30000000-0000-4000-8000-000000050202', '20000000-0000-4000-8000-000000000502', 'B', 'since'),
    ('30000000-0000-4000-8000-000000050203', '20000000-0000-4000-8000-000000000502', 'C', 'during'),
    ('30000000-0000-4000-8000-000000050204', '20000000-0000-4000-8000-000000000502', 'D', 'until'),
    ('30000000-0000-4000-8000-000000050301', '20000000-0000-4000-8000-000000000503', 'A', 'while'),
    ('30000000-0000-4000-8000-000000050302', '20000000-0000-4000-8000-000000000503', 'B', 'during'),
    ('30000000-0000-4000-8000-000000050303', '20000000-0000-4000-8000-000000000503', 'C', 'because'),
    ('30000000-0000-4000-8000-000000050304', '20000000-0000-4000-8000-000000000503', 'D', 'although')
ON CONFLICT DO NOTHING;

INSERT INTO answer_keys (question_id, correct_option_id) VALUES
    ('20000000-0000-4000-8000-000000000501', '30000000-0000-4000-8000-000000050101'),
    ('20000000-0000-4000-8000-000000000502', '30000000-0000-4000-8000-000000050202'),
    ('20000000-0000-4000-8000-000000000503', '30000000-0000-4000-8000-000000050301')
ON CONFLICT DO NOTHING;

-- Listening Part 2 sample: left as a draft so the publish step can be demonstrated.
INSERT INTO lessons (id, slug, title, description, toeic_part, skill, status, version, created_by) VALUES
    ('10000000-0000-4000-8000-000000000002', 'listening-part2-sample', 'Part 2 sample: question and response',
     'Three original question-response items with synthesized fixture audio.', 2, 'listening', 'draft', 1,
     '00000000-0000-4000-8000-0000000000a1')
ON CONFLICT DO NOTHING;

INSERT INTO questions (id, lesson_id, prompt, position, audio_url, explanation) VALUES
    ('20000000-0000-4000-8000-000000000201', '10000000-0000-4000-8000-000000000002',
     'Listen to the question and choose the best response.', 1, '/media/fixtures/part2-q1.wav',
     'A "where" question asks for a place, so "In conference room B" is the only response that gives a location.'),
    ('20000000-0000-4000-8000-000000000202', '10000000-0000-4000-8000-000000000002',
     'Listen to the question and choose the best response.', 2, '/media/fixtures/part2-q2.wav',
     'A "when" question asks for a time, so "Probably by Friday" answers it.'),
    ('20000000-0000-4000-8000-000000000203', '10000000-0000-4000-8000-000000000002',
     'Listen to the question and choose the best response.', 3, '/media/fixtures/part2-q3.wav',
     '"Would you like me to ...?" is an offer; accepting it with thanks is the natural response.')
ON CONFLICT DO NOTHING;

INSERT INTO question_options (id, question_id, label, text) VALUES
    ('30000000-0000-4000-8000-000000020101', '20000000-0000-4000-8000-000000000201', 'A', 'In conference room B.'),
    ('30000000-0000-4000-8000-000000020102', '20000000-0000-4000-8000-000000000201', 'B', 'At three o''clock.'),
    ('30000000-0000-4000-8000-000000020103', '20000000-0000-4000-8000-000000000201', 'C', 'Yes, I met him yesterday.'),
    ('30000000-0000-4000-8000-000000020201', '20000000-0000-4000-8000-000000000202', 'A', 'It prints in color.'),
    ('30000000-0000-4000-8000-000000020202', '20000000-0000-4000-8000-000000000202', 'B', 'Probably by Friday.'),
    ('30000000-0000-4000-8000-000000020203', '20000000-0000-4000-8000-000000000202', 'C', 'On the second floor.'),
    ('30000000-0000-4000-8000-000000020301', '20000000-0000-4000-8000-000000000203', 'A', 'That would be very helpful, thanks.'),
    ('30000000-0000-4000-8000-000000020302', '20000000-0000-4000-8000-000000000203', 'B', 'A monthly sales report.'),
    ('30000000-0000-4000-8000-000000020303', '20000000-0000-4000-8000-000000000203', 'C', 'I viewed it on the screen.')
ON CONFLICT DO NOTHING;

INSERT INTO answer_keys (question_id, correct_option_id) VALUES
    ('20000000-0000-4000-8000-000000000201', '30000000-0000-4000-8000-000000020101'),
    ('20000000-0000-4000-8000-000000000202', '30000000-0000-4000-8000-000000020202'),
    ('20000000-0000-4000-8000-000000000203', '30000000-0000-4000-8000-000000020301')
ON CONFLICT DO NOTHING;

COMMIT;
