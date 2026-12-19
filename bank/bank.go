package bank

import (
	"errors"
	"fmt"
)

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []string
}

func (b *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("the amount must be greater than 0")
	}
	b.Balance += amount
	b.Transactions = append(b.Transactions, fmt.Sprintf("Deposit: %.2f,", amount))
	return nil
}

func (b *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 || amount > b.Balance {
		return errors.New("the amount must be greater than 0 and not more than the balance")
	}
	b.Balance -= amount
	b.Transactions = append(b.Transactions, fmt.Sprintf("Withdraw: %.2f,", amount))
	return nil
}

func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}
