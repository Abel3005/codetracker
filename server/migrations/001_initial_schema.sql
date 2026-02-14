-- CodeTracker initial schema

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS users (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username    VARCHAR(255) NOT NULL UNIQUE,
    email       VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    api_key     VARCHAR(64) NOT NULL UNIQUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_users_api_key ON users (api_key);

CREATE TABLE IF NOT EXISTS projects (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_hash VARCHAR(16) NOT NULL UNIQUE,
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name         VARCHAR(255) NOT NULL,
    description  TEXT NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(user_id, name)
);

CREATE INDEX IF NOT EXISTS idx_projects_user_id ON projects (user_id);

CREATE TABLE IF NOT EXISTS snapshots (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id          UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    message             TEXT NOT NULL DEFAULT '',
    parent_snapshot_id  UUID REFERENCES snapshots(id),
    claude_session_id   VARCHAR(255) NOT NULL DEFAULT '',
    interaction_type    VARCHAR(10) NOT NULL DEFAULT '',
    started_at          TIMESTAMPTZ,
    ended_at            TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_snapshots_project_id ON snapshots (project_id);
CREATE INDEX IF NOT EXISTS idx_snapshots_created_at ON snapshots (created_at);

CREATE TABLE IF NOT EXISTS snapshot_changes (
    id                 BIGSERIAL PRIMARY KEY,
    snapshot_id        UUID NOT NULL REFERENCES snapshots(id) ON DELETE CASCADE,
    file_path          TEXT NOT NULL,
    change_type        VARCHAR(1) NOT NULL,
    file_hash          VARCHAR(64) NOT NULL DEFAULT '',
    previous_file_hash VARCHAR(64) NOT NULL DEFAULT '',
    size               BIGINT NOT NULL DEFAULT 0,
    lines_added        INTEGER NOT NULL DEFAULT 0,
    lines_removed      INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_snapshot_changes_snapshot_id ON snapshot_changes (snapshot_id);

CREATE TABLE IF NOT EXISTS file_contents (
    hash      VARCHAR(64) PRIMARY KEY,
    content   TEXT NOT NULL,
    size      BIGINT NOT NULL DEFAULT 0,
    stored_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS conversations (
    id          BIGSERIAL PRIMARY KEY,
    project_id  UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    session_id  VARCHAR(255) NOT NULL,
    line_index  INTEGER NOT NULL,
    entry_type  VARCHAR(50) NOT NULL DEFAULT '',
    message     JSONB NOT NULL DEFAULT '{}',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(project_id, session_id, line_index)
);

CREATE INDEX IF NOT EXISTS idx_conversations_project_session ON conversations (project_id, session_id);
