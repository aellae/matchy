-- +goose Up
-- Where someone's suggestions start from. Empty means no limit. Only the owner
-- sees these: they narrow their own list and hide nobody from anyone else.
ALTER TABLE profiles
    ADD COLUMN min_age smallint CHECK (min_age BETWEEN 18 AND 120),
    ADD COLUMN max_age smallint CHECK (max_age BETWEEN 18 AND 120),
    ADD COLUMN max_km  integer CHECK (max_km BETWEEN 1 AND 20000),
    ADD CONSTRAINT profiles_ages_check CHECK (min_age <= max_age);

-- +goose Down
ALTER TABLE profiles DROP CONSTRAINT profiles_ages_check, DROP COLUMN min_age, DROP COLUMN max_age, DROP COLUMN max_km;
