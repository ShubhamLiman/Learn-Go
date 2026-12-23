package pointers

import (
	"testing"
)

func assertBalance(t testing.TB, wallet Wallet, want Bitcoin) {
	t.Helper()
	balance := wallet.Balance()
	if balance != want {
		t.Errorf("expected %s but got %s", want, balance)
	}
}
func TestWallet(t *testing.T) {

	t.Run("Deposit into wallet", func(t *testing.T) {
		wallet := Wallet{}

		wallet.Deposit(Bitcoin(10))

		want := Bitcoin(10)

		assertBalance(t, wallet, want)
	})

	t.Run("withdraw from wallet", func(t *testing.T) {
		wallet := Wallet{balance: Bitcoin(20)}

		wallet.Withdraw(Bitcoin(10))

		want := Bitcoin(10)

		assertBalance(t, wallet, want)

	})

	t.Run("withdraw insufficient funds", func(t *testing.T) {
		wallet := Wallet{balance: Bitcoin(20)}
		err := wallet.Withdraw(Bitcoin(100))

		want := Bitcoin(20)
		assertBalance(t, wallet, want)

		if err == nil {
			t.Error("wanted an error but didn't get one")
		}

	})
}
