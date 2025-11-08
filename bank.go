package main

import "fmt"

type BankAcount struct {
	owner   string
	balance float64
}

func (a *BankAcount) Deposit(amount float64) {
	a.balance += amount
	fmt.Printf("deposited $%.2f successfully!\n", amount)
}

func (a *BankAcount) Withdraw(amount float64) {
	if amount > a.balance {
		fmt.Println("Insufficiant balance!")
	} else {
		a.balance -= amount
		fmt.Printf("Withdraw $%.2f successfully!\n", amount)
	}
}

func (a *BankAcount) CheckBalnce() {
	fmt.Printf("current balance of %s: $%.2f\n", a.owner, a.balance)
}

func main() {

	acount := BankAcount{owner: "shahid", balance: 20000}

	acount.CheckBalnce()
	acount.Deposit(2000)
	acount.CheckBalnce()
	acount.Withdraw(15000)
	acount.CheckBalnce()
}
