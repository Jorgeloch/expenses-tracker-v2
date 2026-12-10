package persistence

// Models lists every GORM model, so tests can check each one against the migrated schema.
// Add every new model here.
func Models() []any {
	return []any{
		&userModel{},
		&bankModel{},
		&bankAccountModel{},
		&cardModel{},
		&expenseModel{},
		&installmentModel{},
		&incomeModel{},
		&recurringExpenseModel{},
		&occurrenceOverrideModel{},
		&invoiceImportModel{},
		&invoiceImportRowModel{},
		&tagModel{},
		&tagRuleModel{},
		&tagRuleActionModel{},
		&tagAssignmentModel{},
		&refreshTokenModel{},
	}
}
