ALTER TABLE practice_set_revisions
    DROP CONSTRAINT practice_set_revisions_source_digests_check,
    DROP CONSTRAINT practice_set_revisions_review_check,
    DROP COLUMN source_digests,
    DROP COLUMN published_payload,
    DROP COLUMN reviewed_at,
    DROP COLUMN reviewed_by;
