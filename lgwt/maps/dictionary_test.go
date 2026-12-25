package maps

import "testing"

func TestSearch(t *testing.T) {
	var dictionary = map[string]string{
		"test": "this is just a test",
	}
	word := "test"
	got := Search(dictionary, word)
	want := "this is just a test"

	if got != want {
		t.Errorf("Wanted: %q for: %q but got: %q", want, word, got)
	}
}
