-- One-off expenses and the installments of credit expenses.

-- +goose Up
CREATE TABLE expenses (
    id                uuid        PRIMARY KEY,
    user_id           uuid        NOT NULL REFERENCES users (id),
    description       text        NOT NULL,
    amount_cents      bigint      NOT NULL CHECK (amount_cents > 0),
    method            text        NOT NULL CHECK (method IN ('CASH', 'CREDIT')),
    kind              text        NOT NULL CHECK (kind IN ('PURCHASE', 'FEE', 'REFUND')),
    source            text        NOT NULL CHECK (source IN ('MANUAL', 'INVOICE')),
    date              date        NOT NULL,
    bank_account_id   uuid        REFERENCES bank_accounts (id),
    card_id           uuid        REFERENCES cards (id),
    installment_count smallint    NOT NULL,

    created_at        timestamptz NOT NULL DEFAULT now(),
    created_by        uuid,
    updated_at        timestamptz NOT NULL DEFAULT now(),
    updated_by        uuid,
    deleted_at        timestamptz,
    deleted_by        uuid,

    -- Credit expenses go to an account's bill in 1+ installments; cash ones have neither.
    CONSTRAINT expenses_method_shape CHECK (
        (method = 'CREDIT' AND bank_account_id IS NOT NULL AND installment_count >= 1)
        OR (method = 'CASH' AND bank_account_id IS NULL AND card_id IS NULL AND installment_count = 0)
    )
);

CREATE INDEX expenses_user_date_idx ON expenses (user_id, date) WHERE deleted_at IS NULL;
CREATE INDEX expenses_bank_account_idx ON expenses (bank_account_id) WHERE deleted_at IS NULL;

CREATE TABLE installments (
    id           uuid        PRIMARY KEY,
    expense_id   uuid        NOT NULL REFERENCES expenses (id),
    number       smallint    NOT NULL CHECK (number >= 1),
    total        smallint    NOT NULL CHECK (total >= number),
    amount_cents bigint      NOT NULL,
    -- The bill's month, stored as its first day.
    competence   date        NOT NULL CHECK (competence = date_trunc('month', competence)),

    created_at   timestamptz NOT NULL DEFAULT now(),
    created_by   uuid,
    updated_at   timestamptz NOT NULL DEFAULT now(),
    updated_by   uuid,
    deleted_at   timestamptz,
    deleted_by   uuid
);

CREATE UNIQUE INDEX installments_expense_number_live_uq ON installments (expense_id, number) WHERE deleted_at IS NULL;
CREATE INDEX installments_competence_idx ON installments (competence) WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE installments;
DROP TABLE expenses;
