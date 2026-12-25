-- Custom recipes, saved over the API. The config file's profiles are not here. An
-- observation keeps its own copy of the profile it used, so a recipe can go at any time.

CREATE TABLE recipes (
    id           TEXT PRIMARY KEY,
    profile_json TEXT NOT NULL,
    saved_at     INTEGER NOT NULL
) STRICT;
