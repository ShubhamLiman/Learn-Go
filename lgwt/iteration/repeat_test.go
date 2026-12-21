package iteration

import (
	"fmt"
	"testing"
)

func TestRepeat(t *testing.T) {
	t.Run("Repeat a 5 times", func(t *testing.T) {
		repeat := Repeat("a", 5)
		expected := "aaaaa"

		assertCorrectMessage(t, repeat, expected)
	})

	t.Run("Repeat b 4 times", func(t *testing.T) {
		repeat := Repeat("b", 4)
		expected := "bbbb"

		assertCorrectMessage(t, repeat, expected)
	})

	t.Run("Repeat c 0 times", func(t *testing.T) {
		repeat := Repeat("c", 0)
		expected := ""

		assertCorrectMessage(t, repeat, expected)
	})
}
func BenchmarkRepeat(b *testing.B) {
	for b.Loop() {
		Repeat("a", 5)
	}
}

func assertCorrectMessage(t testing.TB, repeat, expected string) {
	t.Helper()
	if repeat != expected {
		t.Errorf("expected %q but got %q", expected, repeat)
	}
}

func ExampleRepeat() {
	repeat := Repeat("d", 10)
	fmt.Println(repeat)
	//output: dddddddddd
}
