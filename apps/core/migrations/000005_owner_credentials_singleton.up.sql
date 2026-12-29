-- Enforce the single-owner credential invariant at the database boundary.
-- If legacy data contains multiple credential rows, fail migration rather than
-- silently deleting or selecting one of the credentials.
CREATE UNIQUE INDEX IF NOT EXISTS idx_owner_credentials_singleton
    ON owner_credentials ((TRUE));
