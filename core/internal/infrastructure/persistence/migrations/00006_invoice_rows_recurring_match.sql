-- Invoice rows can match an occurrence of a recurring expense charged to the account (a
-- subscription), so confirming an invoice doesn't count it twice.

-- +goose Up
ALTER TABLE invoice_import_rows
    ADD COLUMN matched_recurring_expense_id uuid REFERENCES recurring_expenses (id);

ALTER TABLE invoice_import_rows DROP CONSTRAINT invoice_import_rows_matched_expense;
ALTER TABLE invoice_import_rows ADD CONSTRAINT invoice_import_rows_matched_expense CHECK (
    (match IN ('MATCHED', 'EXTRA'))
        = (num_nonnulls(matched_expense_id, matched_recurring_expense_id) = 1)
    AND num_nonnulls(matched_expense_id, matched_recurring_expense_id) <= 1
);

-- +goose Down
ALTER TABLE invoice_import_rows DROP CONSTRAINT invoice_import_rows_matched_expense;
DELETE FROM invoice_import_rows WHERE matched_recurring_expense_id IS NOT NULL;
ALTER TABLE invoice_import_rows ADD CONSTRAINT invoice_import_rows_matched_expense CHECK (
    (match IN ('MATCHED', 'EXTRA')) = (matched_expense_id IS NOT NULL)
);
ALTER TABLE invoice_import_rows DROP COLUMN matched_recurring_expense_id;
