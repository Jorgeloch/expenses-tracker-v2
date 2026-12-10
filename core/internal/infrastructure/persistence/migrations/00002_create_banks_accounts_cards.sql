-- Fixed list of banks, the users' credit accounts at them, and the accounts' cards.

-- +goose Up
CREATE TABLE banks (
    code       text        PRIMARY KEY,
    name       text        NOT NULL,

    created_at timestamptz NOT NULL DEFAULT now(),
    created_by uuid,
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by uuid,
    deleted_at timestamptz,
    deleted_by uuid
);

-- The codes match the `bank` column of the scripts/faturas CSV. created_by NULL = system.
INSERT INTO banks (code, name) VALUES
    ('inter',  'Inter'),
    ('nubank', 'Nubank');

-- A user may have several accounts at the same bank, so (user_id, bank_code) isn't unique.
CREATE TABLE bank_accounts (
    id          uuid        PRIMARY KEY,
    user_id     uuid        NOT NULL REFERENCES users (id),
    bank_code   text        NOT NULL REFERENCES banks (code),
    nickname    text        NOT NULL DEFAULT '',
    closing_day smallint    NOT NULL CHECK (closing_day BETWEEN 1 AND 31),
    due_day     smallint    NOT NULL CHECK (due_day BETWEEN 1 AND 31),

    created_at  timestamptz NOT NULL DEFAULT now(),
    created_by  uuid,
    updated_at  timestamptz NOT NULL DEFAULT now(),
    updated_by  uuid,
    deleted_at  timestamptz,
    deleted_by  uuid
);

CREATE INDEX bank_accounts_user_idx ON bank_accounts (user_id) WHERE deleted_at IS NULL;

-- user_id is denormalized from the account so every query can be scoped to the user.
CREATE TABLE cards (
    id              uuid        PRIMARY KEY,
    user_id         uuid        NOT NULL REFERENCES users (id),
    bank_account_id uuid        NOT NULL REFERENCES bank_accounts (id),
    last_digits     char(4)     NOT NULL CHECK (last_digits ~ '^[0-9]{4}$'),
    nickname        text        NOT NULL DEFAULT '',

    created_at      timestamptz NOT NULL DEFAULT now(),
    created_by      uuid,
    updated_at      timestamptz NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    deleted_by      uuid
);

-- A deleted card frees its last digits.
CREATE UNIQUE INDEX cards_account_digits_live_uq ON cards (bank_account_id, last_digits) WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE cards;
DROP TABLE bank_accounts;
DROP TABLE banks;
