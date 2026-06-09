-- Schema for the shareable-resources POC.
-- Re-runnable: every statement is guarded with IF NOT EXISTS.

-- Shareable entities ---------------------------------------------------------

CREATE TABLE IF NOT EXISTS trading_accounts (
    id   BIGINT PRIMARY KEY,
    name TEXT   NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS portfolios (
    id   BIGINT PRIMARY KEY,
    name TEXT   NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS strategies (
    id   BIGINT PRIMARY KEY,
    name TEXT   NOT NULL DEFAULT ''
);

-- Shares ---------------------------------------------------------------------
-- id is the 32-char hex guid, which is also the share token.
-- resource_type/resource_id identify the shared entity.

CREATE TABLE IF NOT EXISTS shared_resources (
    id             TEXT        PRIMARY KEY,
    resource_type  TEXT        NOT NULL,
    resource_id    BIGINT      NOT NULL,
    expires_at_utc TIMESTAMPTZ NOT NULL,
    type           TEXT        NOT NULL
);

-- SharesFor() looks shares up by the entity they point at.
CREATE INDEX IF NOT EXISTS idx_shared_resources_entity
    ON shared_resources (resource_type, resource_id);
