// Package v1 is the contract of version 1 of the REST API: the controller interfaces, with
// the swag annotations that generate the OpenAPI doc. Request and response bodies are the
// application DTOs (internal/application/<module>/dto), wrapped in the shared.Response
// envelope ({object} shared.Response{data=dto.X}); listings wrap a shared.Page
// (shared.Response{data=shared.Page{items=[]dto.X}}); errors are shared.ErrorResponse.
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
//	@description				Amounts are decimal strings with a dot ("1234.56") and months are "YYYY-MM". Every JSON response is an envelope {"status": "success"|"error", "message", "data", "timestamp"}; errors carry {"code"} as data. Listings are paginated with ?page=&pageSize= (default 1 and 20, at most 100) and their data is {"items", "page", "pageSize", "totalItems", "totalPages"}. 204 responses and the event streams are not wrapped.
//	@BasePath					/api/v1
//	@securityDefinitions.apikey	BearerAuth
//	@in							header
//	@name						Authorization
//	@description				Access token from /auth/login, sent as "Bearer <token>".
//
//go:generate go run github.com/swaggo/swag/cmd/swag@v1.16.6 init --dir ./,../../api/shared,../../../application --generalInfo doc.go --output ./swagger --outputTypes go,json,yaml --instanceName v1 --parseFuncBody
package v1
