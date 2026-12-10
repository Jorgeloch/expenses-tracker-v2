-- Refresh tokens (ADR 0031): the opaque secrets that renew the short-lived access tokens.
-- Only the SHA-256 of a secret is stored. A login starts a family; every refresh marks the
-- presented token used and adds its successor to the same family, so presenting a used
-- token again reveals a replay and the whole family is revoked.

-- +goose Up
CREATE TABLE refresh_tokens (
    id                uuid        PRIMARY KEY,
    user_id           uuid        NOT NULL REFERENCES users (id),
    family_id         uuid        NOT NULL,
    token_hash        text        NOT NULL CHECK (token_hash <> ''),
    expires_at        timestamptz NOT NULL,
    family_expires_at timestamptz NOT NULL,
    used_at           timestamptz,
    revoked_at        timestamptz,

    created_at        timestamptz NOT NULL DEFAULT now(),
    created_by        uuid,
    updated_at        timestamptz NOT NULL DEFAULT now(),
    updated_by        uuid,
    deleted_at        timestamptz,
    deleted_by        uuid
);

-- Not a partial index, unlike every other uniqueness rule: reuse detection must find a
-- token that was revoked or soft-deleted (an erased account's), and a hash is never reused.
CREATE UNIQUE INDEX refresh_tokens_token_hash_uq ON refresh_tokens (token_hash);
CREATE INDEX refresh_tokens_family_idx ON refresh_tokens (family_id);
CREATE INDEX refresh_tokens_user_idx ON refresh_tokens (user_id);

-- +goose Down
DROP TABLE refresh_tokens;
