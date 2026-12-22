package pointers

import (
	"testing"
)

func TestWallet(t *testing.T) {
	wallet := Wallet{}

	wallet.Deposit(Bitcoin(10))
	balance := wallet.Balance()
	want := Bitcoin(9)

	if balance != want {
		t.Errorf("expected %s but got %s", want, balance)
	}
}
