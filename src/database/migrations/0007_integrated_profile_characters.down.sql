ALTER TABLE onboarding
    ALTER COLUMN current_level DROP DEFAULT,
    ALTER COLUMN evaluated_band DROP DEFAULT,
    ALTER COLUMN diagnostic_correct_count DROP DEFAULT,
    ALTER COLUMN diagnostic_total_count DROP DEFAULT,
    ALTER COLUMN diagnostic_skipped_count DROP DEFAULT,
    ALTER COLUMN listening_correct_count DROP DEFAULT,
    ALTER COLUMN listening_total_count DROP DEFAULT,
    ALTER COLUMN reading_correct_count DROP DEFAULT,
    ALTER COLUMN reading_total_count DROP DEFAULT;

ALTER TABLE profiles
    DROP COLUMN version,
    DROP COLUMN avatar_asset_id;

DROP TABLE character_assets;
