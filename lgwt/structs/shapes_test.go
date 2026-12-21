package structs

import "testing"

func TestPerimeter(t *testing.T) {
	rect := Rectangle{10.0, 10.0}
	got := Perimeter(rect)
	want := 40.0

	if got != want {
		t.Errorf("want:%.2f, got:%.2f", want, got)
	}
}

func TestArea(t *testing.T) {

	checkArea := func(t testing.TB, shape Shape, want float64) {
		t.Helper()
		if shape.Area() != want {
			t.Errorf("want:%g, got:%g", want, shape.Area())
		}
	}

	var s Shape
	t.Run("Test area of rectangle", func(t *testing.T) {
		s = Rectangle{12.0, 6.0}
		want := 72.0

		checkArea(t, s, want)
	})

	t.Run("Test area of circle", func(t *testing.T) {
		s = Circle{10}
		want := 314.1592653589793

		checkArea(t, s, want)
	})
}
