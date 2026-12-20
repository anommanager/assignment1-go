package bank

import (
	"errors"
	"fmt"
	"math"
)

type Transaction struct {
	Type   string
	Amount float64
}

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	transactions  []Transaction
}

func NewBankAccount(number, holder string) *BankAccount {
	return &BankAccount{AccountNumber: number, HolderName: holder}
}

func isValidPositiveAmount(amount float64) bool {
	return !math.IsNaN(amount) && !math.IsInf(amount, 0) && amount > 0
}

func (a *BankAccount) Deposit(amount float64) error {
	if !isValidPositiveAmount(amount) {
		return errors.New("deposit amount must be greater than 0")
	}
	a.Balance += amount
	a.transactions = append(a.transactions, Transaction{Type: "deposit", Amount: amount})
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if !isValidPositiveAmount(amount) {
		return errors.New("withdrawal amount must be greater than 0")
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient funds: balance is %.2f, requested %.2f", a.Balance, amount)
	}
	a.Balance -= amount
	a.transactions = append(a.transactions, Transaction{Type: "withdrawal", Amount: amount})
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func (a *BankAccount) History() []Transaction {
	return append([]Transaction(nil), a.transactions...)
}
