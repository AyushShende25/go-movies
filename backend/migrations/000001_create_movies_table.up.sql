CREATE TABLE IF NOT EXISTS movies (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    title TEXT NOT NULL CHECK (char_length(title) <= 500),
    release_date DATE NOT NULL,
    runtime INTEGER NOT NULL CHECK (runtime > 0),
    mpaa_rating TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    image TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ DEFAULT NOW()
)