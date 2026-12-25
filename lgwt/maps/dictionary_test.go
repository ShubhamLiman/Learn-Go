package maps

import "testing"

func TestSearch(t *testing.T) {
	dictionary := Dictionary{"test": "this is just a test"}
	word := "test"
	got := dictionary.Search(word)
	want := "this is just a test"

	if got != want {
		t.Errorf("Wanted: %q for: %q but got: %q", want, word, got)
	}
}
