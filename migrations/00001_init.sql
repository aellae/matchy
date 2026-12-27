-- +goose Up
-- Text that ignores upper and lower case when compared, for usernames, email
-- addresses and tags: "Mochi" and "mochi" must not be two accounts.
CREATE EXTENSION IF NOT EXISTS citext;

-- +goose Down
DROP EXTENSION IF EXISTS citext;
