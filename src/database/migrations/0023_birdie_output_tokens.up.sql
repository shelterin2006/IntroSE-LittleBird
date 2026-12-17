-- Output usage was not recorded by earlier builds. Preserve their shared reservations.
ALTER TABLE birdie_quota_reservations
 ADD COLUMN output_tokens integer NOT NULL DEFAULT 0 CHECK (output_tokens >= 0);
