// Package v1 implements version 1 of the REST API. Each controller implements its
// interface from internal/presentation/docs/v1, where the routes are documented.
//
// Controllers only translate HTTP to use-case calls and back; business rules stay in the
// domain and application layers.
package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/bank"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/bankaccount"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/card"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/expense"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/income"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/invoiceimport"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/projection"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/recurringexpense"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/shared"
)

// BasePath is the prefix of every v1 route; it matches @BasePath in docs/v1.
const BasePath = "/api/v1"

// Deps are the use cases and services the v1 routes need.
type Deps struct {
	RegisterUser user.RegisterUser
	LoginUser    user.LoginUser
	GetMe        user.GetMe
	UpdateMe     user.UpdateMe
	DeleteMe     user.DeleteMe

	ListBanks bank.ListBanks

	CreateBankAccount bankaccount.CreateBankAccount
	ListBankAccounts  bankaccount.ListBankAccounts
	GetBankAccount    bankaccount.GetBankAccount
	UpdateBankAccount bankaccount.UpdateBankAccount
	DeleteBankAccount bankaccount.DeleteBankAccount

	CreateCard card.CreateCard
	ListCards  card.ListCards
	UpdateCard card.UpdateCard
	DeleteCard card.DeleteCard

	CreateExpense expense.CreateExpense
	ListExpenses  expense.ListExpenses
	GetExpense    expense.GetExpense
	DeleteExpense expense.DeleteExpense

	CreateIncome          income.CreateIncome
	ListIncomes           income.ListIncomes
	GetIncome             income.GetIncome
	GetIncomeSeries       income.GetIncomeSeries
	UpdateIncome          income.UpdateIncome
	StopIncome            income.StopIncome
	DeleteIncome          income.DeleteIncome
	SetIncomeOccurrence   income.SetIncomeOccurrence
	ClearIncomeOccurrence income.ClearIncomeOccurrence

	CreateRecurringExpense          recurringexpense.CreateRecurringExpense
	ListRecurringExpenses           recurringexpense.ListRecurringExpenses
	GetRecurringExpense             recurringexpense.GetRecurringExpense
	GetRecurringExpenseSeries       recurringexpense.GetRecurringExpenseSeries
	UpdateRecurringExpense          recurringexpense.UpdateRecurringExpense
	StopRecurringExpense            recurringexpense.StopRecurringExpense
	DeleteRecurringExpense          recurringexpense.DeleteRecurringExpense
	SetRecurringExpenseOccurrence   recurringexpense.SetRecurringExpenseOccurrence
	ClearRecurringExpenseOccurrence recurringexpense.ClearRecurringExpenseOccurrence

	UploadInvoice        invoiceimport.UploadInvoice
	ListInvoiceImports   invoiceimport.ListInvoiceImports
	GetInvoiceImport     invoiceimport.GetInvoiceImport
	WatchInvoiceImport   invoiceimport.WatchInvoiceImport
	ConfirmInvoiceImport invoiceimport.ConfirmInvoiceImport

	GetProjection      projection.GetProjection
	GetProjectionMonth projection.GetProjectionMonth

	Tokens shared.TokenVerifier
}

// Mount registers every v1 route under BasePath. Every route except register and login
// needs a bearer token.
func Mount(r gin.IRouter, deps Deps) {
	v1 := r.Group(BasePath)

	users := NewUserController(deps)
	v1.POST("/auth/register", users.Register)
	v1.POST("/auth/login", users.Login)

	authed := v1.Group("", shared.RequireAuth(deps.Tokens))
	authed.GET("/me", users.GetMe)
	authed.PATCH("/me", users.UpdateMe)
	authed.DELETE("/me", users.DeleteMe)

	authed.GET("/banks", NewBankController(deps).List)

	accounts := NewBankAccountController(deps)
	authed.POST("/bank-accounts", accounts.Create)
	authed.GET("/bank-accounts", accounts.List)
	authed.GET("/bank-accounts/:id", accounts.Get)
	authed.PATCH("/bank-accounts/:id", accounts.Update)
	authed.DELETE("/bank-accounts/:id", accounts.Delete)

	cards := NewCardController(deps)
	authed.POST("/bank-accounts/:id/cards", cards.Create)
	authed.GET("/bank-accounts/:id/cards", cards.List)
	authed.PATCH("/cards/:id", cards.Update)
	authed.DELETE("/cards/:id", cards.Delete)

	expenses := NewExpenseController(deps)
	authed.POST("/expenses", expenses.Create)
	authed.GET("/expenses", expenses.List)
	authed.GET("/expenses/:id", expenses.Get)
	authed.DELETE("/expenses/:id", expenses.Delete)

	mountSeries(authed.Group("/incomes"), NewIncomeController(deps))
	mountSeries(authed.Group("/recurring-expenses"), NewRecurringExpenseController(deps))

	imports := NewInvoiceImportController(deps)
	authed.POST("/bank-accounts/:id/invoices", imports.Upload)
	authed.GET("/imports", imports.List)
	authed.GET("/imports/:id", imports.Get)
	authed.GET("/imports/:id/events", imports.Events)
	authed.POST("/imports/:id/confirm", imports.Confirm)

	projections := NewProjectionController(deps)
	authed.GET("/projection", projections.Get)
	authed.GET("/projection/:month", projections.Month)
}

// seriesController is what incomes and recurring expenses have in common.
type seriesController interface {
	Create(*gin.Context)
	List(*gin.Context)
	Get(*gin.Context)
	Series(*gin.Context)
	Update(*gin.Context)
	Stop(*gin.Context)
	Delete(*gin.Context)
	SetOccurrence(*gin.Context)
	ClearOccurrence(*gin.Context)
}

// mountSeries registers the routes of a recurring resource on its group.
func mountSeries(g *gin.RouterGroup, ctl seriesController) {
	g.POST("", ctl.Create)
	g.GET("", ctl.List)
	g.GET("/:id", ctl.Get)
	g.GET("/:id/series", ctl.Series)
	g.PATCH("/:id", ctl.Update)
	g.POST("/:id/stop", ctl.Stop)
	g.DELETE("/:id", ctl.Delete)
	g.PUT("/:id/occurrences/:date", ctl.SetOccurrence)
	g.DELETE("/:id/occurrences/:date", ctl.ClearOccurrence)
}
