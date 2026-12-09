-- Users. Every table carries the same six audit columns (see persistence.AuditModel):
-- created_at/created_by, updated_at/updated_by, deleted_at/deleted_by.
-- Rows are soft-deleted, so every uniqueness rule is a partial index on live rows.

-- +goose Up
CREATE TABLE users (
    id            uuid        PRIMARY KEY,
    name          text        NOT NULL,
    email         text        NOT NULL,
    password_hash text        NOT NULL,

    created_at    timestamptz NOT NULL DEFAULT now(),
    created_by    uuid,
    updated_at    timestamptz NOT NULL DEFAULT now(),
    updated_by    uuid,
    deleted_at    timestamptz,
    deleted_by    uuid
);

-- Emails are stored lowercased by the domain; a deleted account frees its email.
CREATE UNIQUE INDEX users_email_live_uq ON users (email) WHERE deleted_at IS NULL;
CREATE INDEX users_deleted_at_idx ON users (deleted_at);

-- +goose Down
DROP TABLE users;
