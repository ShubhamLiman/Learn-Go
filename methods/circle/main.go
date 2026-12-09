package main

import (
	"image"
	"image/color"

	"golang.org/x/tour/pic"
)

type Image struct{}

func (i Image) ColorModel() color.Model {
	return color.RGBAModel
}
func (i Image) Bounds() image.Rectangle {
	return image.Rect(0, 0, 256, 256)
}
func (i Image) At(x, y int) color.Color {
	// v := uint8((x + y) / 2)
	dx := x - 128 // how far left or right of the centre
	dy := y - 128 // how far up or down
	if x == 0 || y == 0 || x == 255 || y == 255 {
		return color.RGBA{0, 0, 0, 255}
	}
	if (dx*dx)+(dy*dy) <= 10000 {
		return color.RGBA{255, 0, 255, 255}
	} else {
		return color.RGBA{255, 255, 255, 255}
	}
}
func main() {
	m := Image{}
	pic.ShowImage(m)
}
