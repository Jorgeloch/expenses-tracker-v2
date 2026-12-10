-- Tags, the tags on items (expenses one by one, incomes and recurring expenses per series)
-- and the tag rules that add them.

-- +goose Up
CREATE TABLE tags (
    id         uuid        PRIMARY KEY,
    user_id    uuid        NOT NULL REFERENCES users (id),
    name       text        NOT NULL CHECK (name <> ''),
    color      text        NOT NULL DEFAULT '' CHECK (color = '' OR color ~ '^#[0-9a-f]{6}$'),
    is_person  boolean     NOT NULL DEFAULT false,

    created_at timestamptz NOT NULL DEFAULT now(),
    created_by uuid,
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by uuid,
    deleted_at timestamptz,
    deleted_by uuid
);

CREATE UNIQUE INDEX tags_user_name_live_uq ON tags (user_id, lower(name)) WHERE deleted_at IS NULL;

CREATE TABLE tag_rules (
    id                     uuid        PRIMARY KEY,
    user_id                uuid        NOT NULL REFERENCES users (id),
    name                   text        NOT NULL CHECK (name <> ''),
    priority               integer     NOT NULL DEFAULT 0 CHECK (priority >= 0),
    enabled                boolean     NOT NULL DEFAULT true,
    applies_to             text        NOT NULL DEFAULT 'ANY'
                                       CHECK (applies_to IN ('EXPENSE', 'RECURRING_EXPENSE', 'INCOME', 'ANY')),
    bank_account_id        uuid        REFERENCES bank_accounts (id),
    card_id                uuid        REFERENCES cards (id),
    description_op         text        CHECK (description_op IN ('CONTAINS', 'STARTS_WITH', 'EQUALS')),
    description_value      text,
    description_normalized text,

    created_at             timestamptz NOT NULL DEFAULT now(),
    created_by             uuid,
    updated_at             timestamptz NOT NULL DEFAULT now(),
    updated_by             uuid,
    deleted_at             timestamptz,
    deleted_by             uuid,

    CONSTRAINT tag_rules_has_condition CHECK (num_nonnulls(bank_account_id, card_id, description_op) >= 1),
    CONSTRAINT tag_rules_card_needs_account CHECK (card_id IS NULL OR bank_account_id IS NOT NULL),
    CONSTRAINT tag_rules_description_shape CHECK (
        num_nulls(description_op, description_value, description_normalized) IN (0, 3)
    )
);

CREATE INDEX tag_rules_user_priority_idx ON tag_rules (user_id, priority) WHERE deleted_at IS NULL;
CREATE INDEX tag_rules_bank_account_idx ON tag_rules (bank_account_id) WHERE deleted_at IS NULL;
CREATE INDEX tag_rules_card_idx ON tag_rules (card_id) WHERE deleted_at IS NULL;

-- A share is a percentage in basis points or a fixed amount; none means the whole amount.
CREATE TABLE tag_rule_actions (
    id                 uuid        PRIMARY KEY,
    rule_id            uuid        NOT NULL REFERENCES tag_rules (id),
    tag_id             uuid        NOT NULL REFERENCES tags (id),
    position           smallint    NOT NULL,
    share_bps          integer     CHECK (share_bps BETWEEN 1 AND 10000),
    share_amount_cents bigint      CHECK (share_amount_cents > 0),

    created_at         timestamptz NOT NULL DEFAULT now(),
    created_by         uuid,
    updated_at         timestamptz NOT NULL DEFAULT now(),
    updated_by         uuid,
    deleted_at         timestamptz,
    deleted_by         uuid,

    CONSTRAINT tag_rule_actions_one_share CHECK (num_nonnulls(share_bps, share_amount_cents) <= 1)
);

CREATE UNIQUE INDEX tag_rule_actions_live_uq ON tag_rule_actions (rule_id, tag_id) WHERE deleted_at IS NULL;
CREATE INDEX tag_rule_actions_tag_idx ON tag_rule_actions (tag_id) WHERE deleted_at IS NULL;

-- An assignment is on exactly one item: an expense, or an income or recurring expense
-- series (series_id is shared by the segments of a series, so it has no FK target).
-- A rule tag the user removed is soft-deleted with dismissed = true, so applying the rules
-- doesn't bring it back.
CREATE TABLE tag_assignments (
    id                  uuid        PRIMARY KEY,
    user_id             uuid        NOT NULL REFERENCES users (id),
    expense_id          uuid        REFERENCES expenses (id),
    income_series_id    uuid,
    recurring_series_id uuid,
    tag_id              uuid        NOT NULL REFERENCES tags (id),
    source              text        NOT NULL CHECK (source IN ('MANUAL', 'RULE')),
    rule_id             uuid        REFERENCES tag_rules (id),
    share_bps           integer     CHECK (share_bps BETWEEN 1 AND 10000),
    share_amount_cents  bigint      CHECK (share_amount_cents > 0),
    dismissed           boolean     NOT NULL DEFAULT false,

    created_at          timestamptz NOT NULL DEFAULT now(),
    created_by          uuid,
    updated_at          timestamptz NOT NULL DEFAULT now(),
    updated_by          uuid,
    deleted_at          timestamptz,
    deleted_by          uuid,

    CONSTRAINT tag_assignments_one_item CHECK (num_nonnulls(expense_id, income_series_id, recurring_series_id) = 1),
    CONSTRAINT tag_assignments_one_share CHECK (num_nonnulls(share_bps, share_amount_cents) <= 1),
    CONSTRAINT tag_assignments_rule_source CHECK ((source = 'RULE') = (rule_id IS NOT NULL)),
    CONSTRAINT tag_assignments_dismissed_deleted CHECK (NOT dismissed OR deleted_at IS NOT NULL)
);

CREATE UNIQUE INDEX tag_assignments_expense_live_uq
    ON tag_assignments (expense_id, tag_id) WHERE deleted_at IS NULL AND expense_id IS NOT NULL;
CREATE UNIQUE INDEX tag_assignments_income_live_uq
    ON tag_assignments (income_series_id, tag_id) WHERE deleted_at IS NULL AND income_series_id IS NOT NULL;
CREATE UNIQUE INDEX tag_assignments_recurring_live_uq
    ON tag_assignments (recurring_series_id, tag_id) WHERE deleted_at IS NULL AND recurring_series_id IS NOT NULL;
CREATE INDEX tag_assignments_tag_idx ON tag_assignments (tag_id) WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE tag_assignments;
DROP TABLE tag_rule_actions;
DROP TABLE tag_rules;
DROP TABLE tags;
