-- 0001_init.sql: Pattern Asset Traceability & Color Scheme Platform schema
-- Idempotent: uses IF NOT EXISTS so migration can be re-run safely.

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS users (
    id          TEXT PRIMARY KEY,
    username    TEXT NOT NULL UNIQUE,
    email       TEXT NOT NULL UNIQUE,
    role        TEXT NOT NULL CHECK (role IN ('admin','reviewer','designer','visitor')),
    status      TEXT NOT NULL DEFAULT 'active',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS sources (
    id                 TEXT PRIMARY KEY,
    title              TEXT NOT NULL,
    author_name        TEXT NOT NULL,
    author_contact     TEXT,
    license_url        TEXT,
    collection_time    TIMESTAMPTZ NOT NULL,
    commercial_use     BOOLEAN NOT NULL DEFAULT FALSE,
    editorial_use      BOOLEAN NOT NULL DEFAULT FALSE,
    internal_use       BOOLEAN NOT NULL DEFAULT TRUE,
    expires_at         TIMESTAMPTZ,
    region             TEXT,
    status             TEXT NOT NULL DEFAULT 'unconfirmed' CHECK (status IN ('unconfirmed','confirmed','rejected')),
    notes              TEXT,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    version            INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS assets (
    id               TEXT PRIMARY KEY,
    source_id        TEXT NOT NULL REFERENCES sources(id) ON DELETE RESTRICT,
    title            TEXT NOT NULL,
    sha256           TEXT NOT NULL UNIQUE,
    mime_type        TEXT NOT NULL,
    size_bytes       BIGINT NOT NULL,
    thumbnail_key    TEXT,
    original_key     TEXT NOT NULL,
    dominant_colors   TEXT[] NOT NULL DEFAULT '{}',
    color_override    TEXT[] NOT NULL DEFAULT '{}',
    status           TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','active','merged','deprecated')),
    merged_into      TEXT,
    replaces         TEXT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    version          INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT chk_assets_self_merge CHECK (merged_into IS NULL OR merged_into <> id)
);

CREATE INDEX IF NOT EXISTS idx_assets_sha256 ON assets(sha256);
CREATE INDEX IF NOT EXISTS idx_assets_source ON assets(source_id);
CREATE INDEX IF NOT EXISTS idx_assets_status ON assets(status);

CREATE TABLE IF NOT EXISTS color_cards (
    id            TEXT PRIMARY KEY,
    name          TEXT NOT NULL,
    code          TEXT NOT NULL UNIQUE,
    hex_value      TEXT NOT NULL,
    rgb_value      TEXT,
    crafts         TEXT[] NOT NULL DEFAULT '{}',
    status         TEXT NOT NULL DEFAULT 'active',
    version        INTEGER NOT NULL DEFAULT 1,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS schemes (
    id            TEXT PRIMARY KEY,
    name          TEXT NOT NULL,
    description   TEXT,
    status        TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','submitted','approved','rejected','archived')),
    favorite      BOOLEAN NOT NULL DEFAULT FALSE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    version       INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS scheme_assets (
    scheme_id      TEXT NOT NULL REFERENCES schemes(id) ON DELETE CASCADE,
    asset_id       TEXT NOT NULL REFERENCES assets(id) ON DELETE RESTRICT,
    display_order  INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (scheme_id, asset_id)
);

CREATE TABLE IF NOT EXISTS scheme_palette (
    scheme_id       TEXT NOT NULL REFERENCES schemes(id) ON DELETE CASCADE,
    color_card_id  TEXT NOT NULL REFERENCES color_cards(id) ON DELETE RESTRICT,
    PRIMARY KEY (scheme_id, color_card_id)
);

CREATE TABLE IF NOT EXISTS export_applications (
    id                TEXT PRIMARY KEY,
    scheme_id         TEXT NOT NULL REFERENCES schemes(id) ON DELETE RESTRICT,
    applicant_id      TEXT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    reviewer_id       TEXT REFERENCES users(id) ON DELETE SET NULL,
    purpose           TEXT NOT NULL CHECK (purpose IN ('presentation','manufacturing','client','archive')),
    notes             TEXT,
    watermark_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    watermark_text    TEXT,
    watermark_opacity INTEGER NOT NULL DEFAULT 30,
    watermark_position TEXT NOT NULL DEFAULT 'center',
    status            TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','approved','rejected','expired','revoked','issued')),
    valid_from        TIMESTAMPTZ NOT NULL,
    valid_until       TIMESTAMPTZ NOT NULL,
    issued_at         TIMESTAMPTZ,
    package_key       TEXT,
    idempotency_key   TEXT UNIQUE,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    version           INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT chk_export_validity CHECK (valid_until >= valid_from)
);

CREATE INDEX IF NOT EXISTS idx_export_scheme ON export_applications(scheme_id);
CREATE INDEX IF NOT EXISTS idx_export_status ON export_applications(status);

CREATE TABLE IF NOT EXISTS risks (
    id           TEXT PRIMARY KEY,
    kind         TEXT NOT NULL CHECK (kind IN ('auth_expiring','auth_expired','missing_source','duplicate_asset','illegal_reference','deprecated_reference')),
    severity     TEXT NOT NULL CHECK (severity IN ('info','warning','critical')),
    asset_id     TEXT,
    scheme_id    TEXT,
    source_id    TEXT,
    message      TEXT NOT NULL,
    resolved     BOOLEAN NOT NULL DEFAULT FALSE,
    resolved_at  TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS audit_entries (
    id            TEXT PRIMARY KEY,
    request_id    TEXT NOT NULL,
    actor_id      TEXT NOT NULL,
    action        TEXT NOT NULL,
    resource      TEXT NOT NULL,
    resource_id   TEXT NOT NULL,
    detail        TEXT,
    occurred_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_audit_resource ON audit_entries(resource, resource_id);
CREATE INDEX IF NOT EXISTS idx_audit_actor ON audit_entries(actor_id);

CREATE TABLE IF NOT EXISTS asset_history (
    id           TEXT PRIMARY KEY,
    asset_id     TEXT NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
    action       TEXT NOT NULL,
    detail       TEXT,
    actor_id     TEXT,
    occurred_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_asset_history_asset ON asset_history(asset_id, occurred_at DESC);
