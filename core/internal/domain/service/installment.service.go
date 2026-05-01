package service

import "github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"

type InstallmentService interface {
	GenerateInstallments(expense entity.Expense) ([]entity.Installment, error)
}
