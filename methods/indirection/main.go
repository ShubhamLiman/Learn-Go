package main

import "fmt"

type Account struct {
	Owner   string
	Balance int
}

func (a *Account) Deposit(n int) { a.Balance += n }

func DepositFunc(a *Account, n int) { a.Balance += n }

func (a Account) Show() { fmt.Println(a.Owner, a.Balance) }

func ShowFunc(a Account) { fmt.Println(a.Owner, a.Balance) }

func main() {
	acc := Account{"Ravi", 10}
	p := &acc

	acc.Deposit(5)    // A
	p.Deposit(5)      // B
	DepositFunc(p, 5) // C
	DepositFunc(p, 5) // D
	fmt.Println(acc.Balance)

	p.Show() // E
	//ShowFunc(p)  // F
	ShowFunc(*p) // G
}
