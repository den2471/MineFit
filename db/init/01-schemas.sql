\c vault;

CREATE TABLE IF NOT EXISTS versions (
    id TEXT PRIMARY KEY,
    name TEXT,
    dependencies JSONB,
    game_versions TEXT[],
    version_type TEXT,
    loaders TEXT[],
    status TEXT,
    date_published TEXT,
    project_id TEXT,
    files JSONB
);

CREATE TABLE IF NOT EXISTS invalid_versions (
    id text PRIMARY KEY
);