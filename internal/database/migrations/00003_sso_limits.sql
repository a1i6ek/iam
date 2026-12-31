-- +goose Up
-- What a single sign-on connection may reach and for how long, and whether the
-- DNS record that proved a domain is still there. A connection made before this
-- reaches every application, and its sessions last as the login flow says.
ALTER TABLE sso_connections
    ADD COLUMN limit_applications     boolean NOT NULL DEFAULT false,
    ADD COLUMN applications           jsonb   NOT NULL DEFAULT '[]',
    ADD COLUMN session_lifetime_hours bigint  NOT NULL DEFAULT 0;
ALTER TABLE sso_connections
    ALTER COLUMN limit_applications DROP DEFAULT,
    ALTER COLUMN applications DROP DEFAULT;

-- A domain is one connection's: two saved at once cannot both list it.
ALTER TABLE sso_domain_verifications ADD COLUMN missing_since timestamptz;
CREATE UNIQUE INDEX idx_sso_domain_verifications_owner ON sso_domain_verifications (domain);

ALTER TABLE user_roles ADD COLUMN sso_excluded boolean NOT NULL DEFAULT false;

-- Which connection a sign-in came through, and the latest it may last.
ALTER TABLE user_sessions
    ADD COLUMN sso_connection_id uuid,
    ADD COLUMN ends_at           timestamptz,
    ADD CONSTRAINT fk_user_sessions_sso_connection FOREIGN KEY (sso_connection_id) REFERENCES sso_connections (id) ON DELETE SET NULL;
ALTER TABLE refresh_tokens
    ADD COLUMN sso_connection_id uuid,
    ADD COLUMN ends_at           timestamptz,
    ADD CONSTRAINT fk_refresh_tokens_sso_connection FOREIGN KEY (sso_connection_id) REFERENCES sso_connections (id) ON DELETE SET NULL;

-- Every sign-in waiting for a second factor after a provider names its
-- connection now, not only one waiting to be linked (link_subject). One waiting
-- as this runs starts again.
DELETE FROM pending_sign_ins WHERE link_connection_id IS NOT NULL;
ALTER TABLE pending_sign_ins RENAME COLUMN link_connection_id TO sso_connection_id;
ALTER TABLE pending_sign_ins DROP COLUMN link_email, ADD COLUMN sso_email varchar(255) NOT NULL DEFAULT '';
ALTER TABLE pending_sign_ins RENAME CONSTRAINT fk_pending_sign_ins_link_connection TO fk_pending_sign_ins_sso_connection;
ALTER INDEX idx_pending_sign_ins_link_connection_id RENAME TO idx_pending_sign_ins_sso_connection_id;

-- +goose Down
-- Lost: which applications a connection may reach and how long its sessions
-- last (every one is unlimited again), which roles it may not give, and which
-- sessions came through it.
DELETE FROM pending_sign_ins WHERE sso_connection_id IS NOT NULL;
ALTER INDEX idx_pending_sign_ins_sso_connection_id RENAME TO idx_pending_sign_ins_link_connection_id;
ALTER TABLE pending_sign_ins RENAME CONSTRAINT fk_pending_sign_ins_sso_connection TO fk_pending_sign_ins_link_connection;
ALTER TABLE pending_sign_ins DROP COLUMN sso_email, ADD COLUMN link_email varchar(255) NOT NULL DEFAULT '';
ALTER TABLE pending_sign_ins RENAME COLUMN sso_connection_id TO link_connection_id;
ALTER TABLE refresh_tokens DROP COLUMN sso_connection_id, DROP COLUMN ends_at;
ALTER TABLE user_sessions DROP COLUMN sso_connection_id, DROP COLUMN ends_at;
ALTER TABLE user_roles DROP COLUMN sso_excluded;
DROP INDEX idx_sso_domain_verifications_owner;
ALTER TABLE sso_domain_verifications DROP COLUMN missing_since;
ALTER TABLE sso_connections
    DROP COLUMN limit_applications,
    DROP COLUMN applications,
    DROP COLUMN session_lifetime_hours;
