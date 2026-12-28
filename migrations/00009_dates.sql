-- +goose Up
CREATE TABLE dates (
    id          bigint PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    -- Who made the latest proposal. The other one has to say yes.
    proposer_id uuid NOT NULL REFERENCES profiles ON DELETE CASCADE,
    invited_id  uuid NOT NULL REFERENCES profiles ON DELETE CASCADE,
    place       text NOT NULL CHECK (char_length(place) BETWEEN 1 AND 120),
    starts_at   timestamptz NOT NULL,
    -- The clock on the wall of that place, such as Europe/Rome.
    time_zone   text NOT NULL,
    status      text NOT NULL CHECK (status IN ('proposed', 'accepted', 'declined', 'cancelled')),
    -- Grows with every change of place or time, so that a yes is always to what
    -- was on the screen.
    revision    integer NOT NULL DEFAULT 1,
    CHECK (proposer_id <> invited_id)
);
CREATE INDEX dates_proposer_idx ON dates (proposer_id, starts_at);
CREATE INDEX dates_invited_idx ON dates (invited_id, starts_at);

ALTER TABLE notifications DROP CONSTRAINT notifications_kind_check;
ALTER TABLE notifications ADD CONSTRAINT notifications_kind_check CHECK (kind IN
    ('squish', 'visit', 'message', 'match', 'unmatch', 'date', 'date-changed', 'date-accepted', 'date-declined', 'date-cancelled'));

-- +goose Down
DELETE FROM notifications WHERE kind LIKE 'date%';
ALTER TABLE notifications DROP CONSTRAINT notifications_kind_check;
ALTER TABLE notifications ADD CONSTRAINT notifications_kind_check CHECK (kind IN ('squish', 'visit', 'message', 'match', 'unmatch'));
DROP TABLE dates;
