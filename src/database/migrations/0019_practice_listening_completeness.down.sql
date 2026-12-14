ALTER TABLE practice_bank_groups
    DROP CONSTRAINT practice_bank_groups_listening_proof_check,
    DROP COLUMN listening_completeness_ref,
    DROP COLUMN listening_descriptor_digest;
