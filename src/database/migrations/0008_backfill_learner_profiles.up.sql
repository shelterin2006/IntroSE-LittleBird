-- Learners created before 0004 (or inserted directly, like the development fixture learner) have no
-- profiles row, so every FG03 profile/onboarding/diagnostic read answers 404. Registration has created
-- the profile in the same transaction since 0004; this backfills the accounts that predate it.
-- The display name is the e-mail local part, which the learner can change on the Hero sheet.
INSERT INTO profiles (user_id, display_name)
SELECT u.id, COALESCE(NULLIF(left(btrim(split_part(u.email, '@', 1)), 80), ''), 'Learner')
FROM users u
WHERE u.role = 'learner'
  AND NOT EXISTS (SELECT 1 FROM profiles p WHERE p.user_id = u.id);
