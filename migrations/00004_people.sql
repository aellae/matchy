-- +goose Up
-- One row per view of a profile.
CREATE TABLE visits (
    id         bigint PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    visitor_id uuid NOT NULL REFERENCES profiles ON DELETE CASCADE,
    visited_id uuid NOT NULL REFERENCES profiles ON DELETE CASCADE,
    visited_at timestamptz NOT NULL,
    CHECK (visitor_id <> visited_id)
);
CREATE INDEX visits_visited_id_idx ON visits (visited_id, visitor_id, visited_at DESC);
CREATE INDEX visits_visitor_id_idx ON visits (visitor_id, visited_at DESC);

-- A match is a squish in both directions. It isn't stored anywhere else.
CREATE TABLE squishes (
    squisher_id uuid NOT NULL REFERENCES profiles ON DELETE CASCADE,
    squished_id uuid NOT NULL REFERENCES profiles ON DELETE CASCADE,
    squished_at timestamptz NOT NULL,
    PRIMARY KEY (squisher_id, squished_id),
    CHECK (squisher_id <> squished_id)
);
CREATE INDEX squishes_squished_id_idx ON squishes (squished_id, squished_at DESC);

CREATE TABLE blocks (
    blocker_id uuid NOT NULL REFERENCES profiles ON DELETE CASCADE,
    blocked_id uuid NOT NULL REFERENCES profiles ON DELETE CASCADE,
    blocked_at timestamptz NOT NULL,
    PRIMARY KEY (blocker_id, blocked_id),
    CHECK (blocker_id <> blocked_id)
);
CREATE INDEX blocks_blocked_id_idx ON blocks (blocked_id);

-- +goose Down
DROP TABLE blocks, squishes, visits;
