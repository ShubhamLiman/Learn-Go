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

func assertNoError(t testing.TB, got error) {
	t.Helper()
	if got != nil {
		t.Fatalf("got an error %q but didn't want one", got.Error())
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

	t.Run("new word", func(t *testing.T) {
		dictionary := Dictionary{}
		word := "test"
		addErr := dictionary.Add(word, "this is just a test")
		assertNoError(t, addErr)
		got, err := dictionary.Search(word)
		want := "this is just a test"

		if err != nil {
			t.Fatal("should find added word:", err)
		}
		assertStrings(t, got, word, want)
	})

	t.Run("existing word", func(t *testing.T) {
		dictionary := Dictionary{"test": "this is just a test"}
		word := "test"
		addErr := dictionary.Add(word, "something else")

		assertError(t, addErr, ErrWordExists)
	})

}

func TestUpdate(t *testing.T) {
	t.Run("existing word", func(t *testing.T) {
		dictionary := Dictionary{"test": "this is just a test"}
		word := "test"
		defination := "something else"
		err := dictionary.Update(word, defination)
		got, err1 := dictionary.Search(word)
		assertNoError(t, err1)
		assertStrings(t, got, word, defination)

		if err != nil {
			t.Fatal("should find word:", err)
		}

	})

	t.Run("Non existing word", func(t *testing.T) {
		dictionary := Dictionary{"test": "this is just a test"}
		word := "apple"
		err := dictionary.Update(word, "steve jobs")
		assertError(t, err, ErrWordDoesNotExist)
		_, err1 := dictionary.Search(word)
		assertError(t, err1, ErrNotFound)

	})
}

func TestDelete(t *testing.T) {
	t.Run("existing word", func(t *testing.T) {
		dictionary := Dictionary{"test": "this is just a test"}
		word := "test"
		errdel := dictionary.Delete(word)
		assertNoError(t, errdel)
		_, errserch := dictionary.Search(word)
		assertError(t, errserch, ErrNotFound)

	})

	t.Run("non-existing word", func(t *testing.T) {
		dictionary := Dictionary{"test": "this is just a test"}
		word := "apple"
		errdel := dictionary.Delete(word)
		assertError(t, errdel, ErrWordDoesNotExist)
	})
}
