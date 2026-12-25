package maps

import "testing"

func assertStrings(t *testing.T, got, word, want string) {
	t.Helper()
	if got != want {
		t.Errorf("Wanted: %q for: %q but got: %q", want, word, got)
	}
}

func assertError(t *testing.T, got, want error) {
	t.Helper()
	if got == nil {
		t.Fatalf("wanted an error but didn't get one")
	}
	if got != want {
		t.Errorf("wanted %q but got %q", want.Error(), got.Error())
	}
}
func TestSearch(t *testing.T) {
	dictionary := Dictionary{"test": "this is just a test"}

	t.Run("Known word", func(t *testing.T) {
		word := "test"
		got, _ := dictionary.Search(word)
		want := "this is just a test"

		assertStrings(t, got, word, want)
	})
	t.Run("Unknown word", func(t *testing.T) {
		word := "apple"
		_, err := dictionary.Search(word)
		assertError(t, err, ErrNotFound)
	})
}

func TestAdd(t *testing.T) {
	word := "test"

	dictionary := Dictionary{}
	dictionary.Add(word, "this is just a test")
	got, err := dictionary.Search(word)
	want := "this is just a test"

	if err != nil {
		t.Fatal("should find added word:", err)
	}
	assertStrings(t, got, word, want)

}
