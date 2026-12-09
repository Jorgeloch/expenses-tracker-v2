package entity

// Bank is reference data: the banks the app supports, seeded by a migration. Code is the
// same value as the `bank` column of the invoice CSV (e.g. "nubank", "inter"). Adding a bank
// means a migration INSERT plus a new interpreter in scripts/faturas.
type Bank struct {
	Code string
	Name string
}
