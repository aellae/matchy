-- +goose Up
-- Someone who takes back a squish hears nothing more from that person, until
-- they squish again.
CREATE TABLE mutes (
    user_id  uuid NOT NULL REFERENCES profiles ON DELETE CASCADE,
    muted_id uuid NOT NULL REFERENCES profiles ON DELETE CASCADE,
    PRIMARY KEY (user_id, muted_id)
);

CREATE TABLE reports (
    reporter_id uuid NOT NULL REFERENCES profiles ON DELETE CASCADE,
    reported_id uuid NOT NULL REFERENCES profiles ON DELETE CASCADE,
    reported_at timestamptz NOT NULL,
    PRIMARY KEY (reporter_id, reported_id),
    CHECK (reporter_id <> reported_id)
);

ALTER TABLE profiles ADD COLUMN last_seen_at timestamptz;

CREATE TABLE notifications (
    id         bigint PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    user_id    uuid NOT NULL REFERENCES profiles ON DELETE CASCADE,
    actor_id   uuid NOT NULL REFERENCES profiles ON DELETE CASCADE,
    kind       text NOT NULL CHECK (kind IN ('squish', 'visit', 'message', 'match', 'unmatch')),
    created_at timestamptz NOT NULL,
    read_at    timestamptz
);
CREATE INDEX notifications_user_id_idx ON notifications (user_id, created_at DESC);
-- While one is unread, the same news again refreshes it instead of adding one.
CREATE UNIQUE INDEX notifications_unread_idx ON notifications (user_id, actor_id, kind) WHERE read_at IS NULL;

-- +goose Down
DROP TABLE notifications;
ALTER TABLE profiles DROP COLUMN last_seen_at;
DROP TABLE reports, mutes;
