ALTER TABLE practice_bank_groups
    ADD COLUMN listening_completeness_ref text,
    ADD COLUMN listening_descriptor_digest bytea,
    ADD CONSTRAINT practice_bank_groups_listening_proof_check CHECK (
        (listening_completeness_ref IS NULL AND listening_descriptor_digest IS NULL)
        OR (
            listening_completeness_ref IS NOT NULL
            AND btrim(listening_completeness_ref) <> ''
            AND listening_descriptor_digest IS NOT NULL
            AND octet_length(listening_descriptor_digest) = 32
        )
    );
