package main

import (
	"errors"
	"fmt"
)

type BankAccount struct {
	Owner string

	Balance int
}

func (account *BankAccount) Deposit(amount int) {

	account.Balance += amount

}

func (account *BankAccount) Withdraw(amount int) error {

	if account.Balance-amount < 0 {
		return errors.New("balance insufficient")
	}
	account.Balance -= amount
	return nil

}

func (account *BankAccount) Info() string {

	return fmt.Sprintf("%s%d", account.Owner, account.Balance)

}
