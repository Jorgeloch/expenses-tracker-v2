// Package v1 is the contract of version 1 of the REST API: the controller interfaces, with
// the swag annotations that generate the OpenAPI doc. Request and response bodies are the
// application DTOs (internal/application/<module>/dto); errors are shared.ErrorResponse.
// The implementations live in internal/presentation/api/v1.
//
// The generated doc goes to ./swagger and is served at /swagger/v1/index.html. Regenerate
// it after changing an interface, an annotation or a schema:
//
//	go generate ./internal/presentation/docs/...
//
//	@title						Expenses Tracker API
//	@version					1.0
//	@description				Personal finance API: bank accounts and cards, expenses with installments, recurring incomes and expenses, monthly projections, tags and credit-card invoice imports.
//	@description				Amounts are decimal strings with a dot ("1234.56") and months are "YYYY-MM". Errors always have the shape {"error": {"code", "message"}}.
//	@BasePath					/api/v1
//	@securityDefinitions.apikey	BearerAuth
//	@in							header
//	@name						Authorization
//	@description				Access token from /auth/login, sent as "Bearer <token>".
//
//go:generate go run github.com/swaggo/swag/cmd/swag@v1.16.6 init --dir ./,../../api/shared,../../../application/user/dto --generalInfo doc.go --output ./swagger --outputTypes go,json,yaml --instanceName v1 --parseFuncBody
package v1
