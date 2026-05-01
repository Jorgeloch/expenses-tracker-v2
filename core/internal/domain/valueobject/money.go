package valueobject

import "math"

type Money struct {
	Amount uint64
}

func CreateMoney(amount uint64) Money {
	return Money{
		Amount: amount,
	}
}

func CreateMoneyFromFloat(amount float64) (Money, error) {
	valueInCents := math.Round(amount * 100)
	return CreateMoney(uint64(valueInCents)), nil
}

func (m Money) Add(other Money) Money {
	return Money{
		Amount: m.Amount + other.Amount,
	}
}
