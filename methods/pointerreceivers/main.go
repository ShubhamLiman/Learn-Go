package main

import "fmt"

type Account struct {
	Owner   string
	Balance int
}

func (a *Account) Deposit(amount int) {
	a.Balance += amount
}

func (a Account) DepositCopy(amount int) {
	a.Balance += amount
}

func (a Account) Print() {
	fmt.Println(a.Owner, a.Balance)
}

func main() {
	a := Account{"Asha", 100}
	a.Deposit(50)
	a.Print()
	a.DepositCopy(30)
	a.Print()

}
