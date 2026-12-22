package pointers

import (
	"testing"
)

func TestWallet(t *testing.T) {
	wallet := Wallet{}

	wallet.Deposit(10)
	balance := wallet.Balance()
	want := 10

	if balance != want {
		t.Errorf("expected '%d' but got '%d'", want, balance)
	}
}
