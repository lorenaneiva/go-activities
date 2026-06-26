package main

import "fmt"

type customer struct {
	id      int
	balance float64
}

type transactionType string

const (
	transactionDeposit    transactionType = "deposit"
	transactionWithdrawal transactionType = "withdrawal"
)

type transaction struct {
	customerID      int
	amount          float64
	transactionType transactionType
}

// Don't touch above this line

func updateBalance(theCustomer *customer, theTransaction transaction) error {
	switch theTransaction.transactionType {
	case transactionDeposit:
		theCustomer.balance += theTransaction.amount
		return nil

	case transactionWithdrawal:
		theCustomer.balance -= theTransaction.amount
		return nil

	default:
		return fmt.Errorf("unknown transaction type")
	}
}

func main() {
	alice := customer{id: 1, balance: 100.0}
	deposit := transaction{customerID: 1, amount: 50, transactionType: transactionDeposit}

	err := updateBalance(&alice, deposit)
	if err == nil {
		fmt.Println(alice)
	} else {
		fmt.Println(err)
	}
}
