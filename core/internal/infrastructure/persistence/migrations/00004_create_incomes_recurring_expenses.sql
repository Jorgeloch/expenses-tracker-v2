-- Incomes (standalone or recurring), recurring expenses, and per-occurrence overrides.
-- Recurring rows store the rule, never the occurrences; series splits share series_id.

-- +goose Up
CREATE TABLE incomes (
    id             uuid        PRIMARY KEY,
    user_id        uuid        NOT NULL REFERENCES users (id),
    series_id      uuid        NOT NULL,
    description    text        NOT NULL,
    amount_cents   bigint      NOT NULL CHECK (amount_cents > 0),
    is_recurring   boolean     NOT NULL,
    date           date,
    frequency      text        CHECK (frequency IN ('WEEKLY', 'MONTHLY', 'YEARLY')),
    interval_count smallint    CHECK (interval_count >= 1),
    start_date     date,
    end_date       date,

    created_at     timestamptz NOT NULL DEFAULT now(),
    created_by     uuid,
    updated_at     timestamptz NOT NULL DEFAULT now(),
    updated_by     uuid,
    deleted_at     timestamptz,
    deleted_by     uuid,

    -- Standalone: a date and no rule. Recurring: a rule and no date.
    CONSTRAINT incomes_recurring_shape CHECK (
        (NOT is_recurring AND date IS NOT NULL
            AND frequency IS NULL AND interval_count IS NULL AND start_date IS NULL AND end_date IS NULL)
        OR (is_recurring AND date IS NULL
            AND frequency IS NOT NULL AND interval_count IS NOT NULL AND start_date IS NOT NULL)
    ),
    CONSTRAINT incomes_end_after_start CHECK (end_date IS NULL OR end_date >= start_date)
);

CREATE INDEX incomes_user_date_idx ON incomes (user_id, date) WHERE deleted_at IS NULL;
CREATE INDEX incomes_user_rule_idx ON incomes (user_id, start_date, end_date) WHERE deleted_at IS NULL;
CREATE INDEX incomes_series_idx ON incomes (series_id) WHERE deleted_at IS NULL;

CREATE TABLE recurring_expenses (
    id              uuid        PRIMARY KEY,
    user_id         uuid        NOT NULL REFERENCES users (id),
    series_id       uuid        NOT NULL,
    description     text        NOT NULL,
    amount_cents    bigint      NOT NULL CHECK (amount_cents > 0),
    frequency       text        NOT NULL CHECK (frequency IN ('WEEKLY', 'MONTHLY', 'YEARLY')),
    interval_count  smallint    NOT NULL CHECK (interval_count >= 1),
    start_date      date        NOT NULL,
    end_date        date,
    bank_account_id uuid        REFERENCES bank_accounts (id),
    card_id         uuid        REFERENCES cards (id),

    created_at      timestamptz NOT NULL DEFAULT now(),
    created_by      uuid,
    updated_at      timestamptz NOT NULL DEFAULT now(),
    updated_by      uuid,
    deleted_at      timestamptz,
    deleted_by      uuid,

    CONSTRAINT recurring_expenses_end_after_start CHECK (end_date IS NULL OR end_date >= start_date),
    CONSTRAINT recurring_expenses_card_needs_account CHECK (card_id IS NULL OR bank_account_id IS NOT NULL)
);

CREATE INDEX recurring_expenses_user_rule_idx ON recurring_expenses (user_id, start_date, end_date) WHERE deleted_at IS NULL;
CREATE INDEX recurring_expenses_series_idx ON recurring_expenses (series_id) WHERE deleted_at IS NULL;
CREATE INDEX recurring_expenses_bank_account_idx ON recurring_expenses (bank_account_id) WHERE deleted_at IS NULL;

-- An override belongs to exactly one income or recurring expense (real FKs on both).
CREATE TABLE occurrence_overrides (
    id                   uuid        PRIMARY KEY,
    income_id            uuid        REFERENCES incomes (id),
    recurring_expense_id uuid        REFERENCES recurring_expenses (id),
    scheduled_date       date        NOT NULL,
    amount_cents         bigint      CHECK (amount_cents > 0),
    skipped              boolean     NOT NULL DEFAULT false,

    created_at           timestamptz NOT NULL DEFAULT now(),
    created_by           uuid,
    updated_at           timestamptz NOT NULL DEFAULT now(),
    updated_by           uuid,
    deleted_at           timestamptz,
    deleted_by           uuid,

    CONSTRAINT occurrence_overrides_one_parent CHECK (num_nonnulls(income_id, recurring_expense_id) = 1),
    -- Either a new amount or skipped, never both.
    CONSTRAINT occurrence_overrides_amount_or_skipped CHECK (skipped <> (amount_cents IS NOT NULL))
);

CREATE UNIQUE INDEX occurrence_overrides_income_live_uq
    ON occurrence_overrides (income_id, scheduled_date) WHERE deleted_at IS NULL AND income_id IS NOT NULL;
CREATE UNIQUE INDEX occurrence_overrides_recurring_expense_live_uq
    ON occurrence_overrides (recurring_expense_id, scheduled_date) WHERE deleted_at IS NULL AND recurring_expense_id IS NOT NULL;

-- +goose Down
DROP TABLE occurrence_overrides;
DROP TABLE recurring_expenses;
DROP TABLE incomes;
