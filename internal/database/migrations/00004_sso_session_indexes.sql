-- +goose NO TRANSACTION
-- +goose Up
-- Finding what to end when a connection is turned off, or its domains must use
-- it: few sign-ins come through one, so its two indexes hold only those.
SET statement_timeout = 0;
DROP INDEX CONCURRENTLY IF EXISTS idx_user_sessions_sso_connection_id;
CREATE INDEX CONCURRENTLY idx_user_sessions_sso_connection_id ON user_sessions (sso_connection_id) WHERE sso_connection_id IS NOT NULL;
DROP INDEX CONCURRENTLY IF EXISTS idx_refresh_tokens_sso_connection_id;
CREATE INDEX CONCURRENTLY idx_refresh_tokens_sso_connection_id ON refresh_tokens (sso_connection_id) WHERE sso_connection_id IS NOT NULL;
DROP INDEX CONCURRENTLY IF EXISTS idx_users_email_domain;
CREATE INDEX CONCURRENTLY idx_users_email_domain ON users (split_part(email, '@', 2)) WHERE email <> '';
RESET statement_timeout;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_users_email_domain;
DROP INDEX CONCURRENTLY IF EXISTS idx_refresh_tokens_sso_connection_id;
DROP INDEX CONCURRENTLY IF EXISTS idx_user_sessions_sso_connection_id;
