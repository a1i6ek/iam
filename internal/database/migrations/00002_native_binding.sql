-- +goose Up
-- Which side bound a sign-in to its session: one waiting now is taken for the
-- browser's, so a native one half way through an upgrade starts again.
ALTER TABLE authorization_requests ADD COLUMN bound_natively boolean NOT NULL DEFAULT false;

-- +goose Down
-- Lost: which waiting sign-ins the native API may answer.
ALTER TABLE authorization_requests DROP COLUMN bound_natively;
