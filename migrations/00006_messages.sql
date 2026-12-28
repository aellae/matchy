-- +goose Up
-- Messages stay when a match ends, but nobody can read them until the two match
-- again.
CREATE TABLE messages (
    id           bigint PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    sender_id    uuid NOT NULL REFERENCES profiles ON DELETE CASCADE,
    recipient_id uuid NOT NULL REFERENCES profiles ON DELETE CASCADE,
    body         text NOT NULL CHECK (char_length(body) BETWEEN 1 AND 2000),
    sent_at      timestamptz NOT NULL,
    read_at      timestamptz,
    CHECK (sender_id <> recipient_id)
);
-- One index for both directions of a conversation.
CREATE INDEX messages_pair_idx ON messages (least(sender_id, recipient_id), greatest(sender_id, recipient_id), id DESC);
CREATE INDEX messages_unread_idx ON messages (recipient_id, sender_id) WHERE read_at IS NULL;

-- +goose Down
DROP TABLE messages;
