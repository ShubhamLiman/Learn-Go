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
	t.Run("Test area of rectangle", func(t *testing.T) {
		rect := Rectangle{12.0, 6.0}
		got := Area(rect)
		want := 72.0

		if got != want {
			t.Errorf("want:%g, got:%g", want, got)
		}
	})

	t.Run("Test area of circle", func(t *testing.T) {
		circle := Circle{10}
		got := Area(circle)
		want := 314.1592653589793

		if got != want {
			t.Errorf("want:%g, got:%g", want, got)
		}
	})
}
