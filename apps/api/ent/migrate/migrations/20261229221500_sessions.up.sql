-- Server-side browser sessions (alexedwards/scs postgresstore).
-- The browser holds only an opaque token in an httpOnly cookie; scs is
-- configured with HashTokenInStore, so `token` here is the SHA-256 hash of
-- the cookie value, never the value itself. `data` is the gob-encoded
-- session (only user_id today), `expiry` is the absolute session deadline.
-- This table is owned by the session store, not Ent: no entity, no
-- household scope, rows are deleted on logout/expiry cleanup.
CREATE TABLE sessions (
 token text PRIMARY KEY,
 data bytea NOT NULL,
 expiry timestamptz NOT NULL
);
CREATE INDEX sessions_expiry_idx ON sessions (expiry);
