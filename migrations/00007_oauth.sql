-- +goose Up
-- Which account at another site opens which account here.
CREATE TABLE oauth_accounts (
    provider text NOT NULL CHECK (provider IN ('42', 'google')),
    subject  text NOT NULL,
    user_id  uuid NOT NULL REFERENCES users ON DELETE CASCADE,
    PRIMARY KEY (provider, subject),
    UNIQUE (user_id, provider)
);

-- Someone new who proved who they are, but still has to choose a username.
CREATE TABLE oauth_signups (
    token_hash bytea PRIMARY KEY,
    provider   text NOT NULL,
    subject    text NOT NULL,
    email      citext NOT NULL,
    first_name text NOT NULL,
    last_name  text NOT NULL,
    expires_at timestamptz NOT NULL
);

-- +goose Down
DROP TABLE oauth_signups, oauth_accounts;
