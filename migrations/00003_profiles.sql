-- +goose Up
-- Cities and districts from GeoNames, filled in by `api migrate`.
CREATE TABLE places (
    id         integer PRIMARY KEY,
    name       text NOT NULL,
    region     text NOT NULL,
    country    text NOT NULL,
    latitude   double precision NOT NULL,
    longitude  double precision NOT NULL,
    population integer NOT NULL,
    district   boolean NOT NULL
);
CREATE INDEX places_position_idx ON places (latitude, longitude);

-- Every spelling of a place, in lowercase and without accents.
CREATE TABLE place_names (
    name     text NOT NULL,
    place_id integer NOT NULL REFERENCES places ON DELETE CASCADE
);
-- text_pattern_ops makes LIKE 'rom%' use the index in every locale.
CREATE INDEX place_names_name_idx ON place_names (name text_pattern_ops);

CREATE TABLE profiles (
    user_id        uuid PRIMARY KEY REFERENCES users ON DELETE CASCADE,
    gender         text CHECK (gender IN ('woman', 'man', 'non-binary')),
    bio            text NOT NULL DEFAULT '',
    latitude       double precision CHECK (latitude BETWEEN -90 AND 90),
    longitude      double precision CHECK (longitude BETWEEN -180 AND 180),
    place_id       integer REFERENCES places,
    -- When the person agreed to share the position of the device. Empty when
    -- they chose a place by hand.
    gps_consent_at timestamptz,
    CHECK (num_nulls(latitude, longitude, place_id) IN (0, 3)),
    CHECK (gps_consent_at IS NULL OR latitude IS NOT NULL)
);
INSERT INTO profiles (user_id) SELECT id FROM users;

-- The genders someone wants to meet. No rows means everyone.
CREATE TABLE profile_seeks (
    user_id uuid NOT NULL REFERENCES profiles ON DELETE CASCADE,
    gender  text NOT NULL CHECK (gender IN ('woman', 'man', 'non-binary')),
    PRIMARY KEY (user_id, gender)
);

CREATE TABLE tags (
    id   integer PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    name text NOT NULL UNIQUE CHECK (name = lower(name))
);
CREATE INDEX tags_name_idx ON tags (name text_pattern_ops);

CREATE TABLE profile_tags (
    user_id uuid NOT NULL REFERENCES profiles ON DELETE CASCADE,
    tag_id  integer NOT NULL REFERENCES tags,
    PRIMARY KEY (user_id, tag_id)
);
CREATE INDEX profile_tags_tag_id_idx ON profile_tags (tag_id);

-- The file has the same name as the id. The lowest position is the profile
-- picture.
CREATE TABLE photos (
    id       uuid PRIMARY KEY,
    user_id  uuid NOT NULL REFERENCES profiles ON DELETE CASCADE,
    position integer NOT NULL
);
CREATE INDEX photos_user_id_idx ON photos (user_id, position);

-- A changed address waits here until its owner opens the link.
ALTER TABLE email_tokens ADD COLUMN new_email citext;
ALTER TABLE email_tokens DROP CONSTRAINT email_tokens_purpose_check;
ALTER TABLE email_tokens ADD CONSTRAINT email_tokens_purpose_check
    CHECK (purpose IN ('confirm', 'reset', 'change-email'));
ALTER TABLE email_tokens ADD CONSTRAINT email_tokens_new_email_check
    CHECK ((purpose = 'change-email') = (new_email IS NOT NULL));

-- +goose Down
DELETE FROM email_tokens WHERE purpose = 'change-email';
ALTER TABLE email_tokens DROP CONSTRAINT email_tokens_new_email_check;
ALTER TABLE email_tokens DROP CONSTRAINT email_tokens_purpose_check;
ALTER TABLE email_tokens ADD CONSTRAINT email_tokens_purpose_check CHECK (purpose IN ('confirm', 'reset'));
ALTER TABLE email_tokens DROP COLUMN new_email;
DROP TABLE photos, profile_tags, tags, profile_seeks, profiles, place_names, places;
