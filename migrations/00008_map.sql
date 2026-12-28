-- +goose Up
-- Being on the map is a choice of its own, apart from sharing a position.
-- The two shifts are drawn once per person and never change: a new one each time
-- could be averaged away.
ALTER TABLE profiles
    ADD COLUMN map_consent_at timestamptz CHECK (map_consent_at IS NULL OR place_id IS NOT NULL),
    ADD COLUMN map_north_km   real NOT NULL DEFAULT (random() - 0.5) * 4,
    ADD COLUMN map_east_km    real NOT NULL DEFAULT (random() - 0.5) * 4;

-- +goose Down
ALTER TABLE profiles DROP COLUMN map_consent_at, DROP COLUMN map_north_km, DROP COLUMN map_east_km;
