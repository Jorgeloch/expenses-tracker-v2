-- Uploaded credit-card invoices, their preview rows, and the link from imported expenses.

-- +goose Up
CREATE TABLE invoice_imports (
    id                   uuid        PRIMARY KEY,
    user_id              uuid        NOT NULL REFERENCES users (id),
    bank_account_id      uuid        NOT NULL REFERENCES bank_accounts (id),
    file_name            text        NOT NULL,
    status               text        NOT NULL CHECK (status IN ('QUEUED', 'EXTRACTING', 'PROCESSING', 'CONCLUDED', 'CONFIRMED', 'FAILED')),
    -- Bill months, stored as their first day.
    requested_competence date        CHECK (requested_competence = date_trunc('month', requested_competence)),
    competence           date        CHECK (competence = date_trunc('month', competence)),
    error                text,
    uploaded_at          timestamptz NOT NULL,

    created_at           timestamptz NOT NULL DEFAULT now(),
    created_by           uuid,
    updated_at           timestamptz NOT NULL DEFAULT now(),
    updated_by           uuid,
    deleted_at           timestamptz,
    deleted_by           uuid,

    CONSTRAINT invoice_imports_failed_has_error CHECK ((status = 'FAILED') = (error IS NOT NULL)),
    CONSTRAINT invoice_imports_preview_has_competence CHECK (
        status NOT IN ('CONCLUDED', 'CONFIRMED') OR competence IS NOT NULL
    )
);

CREATE INDEX invoice_imports_user_idx ON invoice_imports (user_id, uploaded_at) WHERE deleted_at IS NULL;
-- Startup looks for imports a restart interrupted.
CREATE INDEX invoice_imports_in_progress_idx ON invoice_imports (status)
    WHERE deleted_at IS NULL AND status IN ('QUEUED', 'EXTRACTING', 'PROCESSING');

CREATE TABLE invoice_import_rows (
    id                 uuid        PRIMARY KEY,
    import_id          uuid        NOT NULL REFERENCES invoice_imports (id),
    position           integer     NOT NULL CHECK (position >= 0),
    match              text        NOT NULL CHECK (match IN ('MATCHED', 'MISSING', 'UNKNOWN_CARD', 'EXTRA')),
    date               date        NOT NULL,
    amount_cents       bigint      NOT NULL CHECK (amount_cents > 0),
    description        text        NOT NULL,
    card_digits        text        CHECK (card_digits ~ '^[0-9]{4}$'),
    installment_number smallint,
    installment_total  smallint,
    kind               text        NOT NULL CHECK (kind IN ('PURCHASE', 'FEE', 'REFUND')),
    card_id            uuid        REFERENCES cards (id),
    matched_expense_id uuid        REFERENCES expenses (id),

    created_at         timestamptz NOT NULL DEFAULT now(),
    created_by         uuid,
    updated_at         timestamptz NOT NULL DEFAULT now(),
    updated_by         uuid,
    deleted_at         timestamptz,
    deleted_by         uuid,

    CONSTRAINT invoice_import_rows_installment CHECK (
        (installment_number IS NULL AND installment_total IS NULL)
        OR (installment_number >= 1 AND installment_total >= installment_number)
    ),
    CONSTRAINT invoice_import_rows_matched_expense CHECK (
        (match IN ('MATCHED', 'EXTRA')) = (matched_expense_id IS NOT NULL)
    )
);

CREATE UNIQUE INDEX invoice_import_rows_position_live_uq ON invoice_import_rows (import_id, position) WHERE deleted_at IS NULL;

ALTER TABLE expenses ADD COLUMN source_import_id uuid REFERENCES invoice_imports (id);
ALTER TABLE expenses ADD CONSTRAINT expenses_import_source CHECK (source_import_id IS NULL OR source = 'INVOICE');

-- +goose Down
ALTER TABLE expenses DROP CONSTRAINT expenses_import_source;
ALTER TABLE expenses DROP COLUMN source_import_id;
DROP TABLE invoice_import_rows;
DROP TABLE invoice_imports;
