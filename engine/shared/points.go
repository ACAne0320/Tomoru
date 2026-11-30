package shared

import "image"

type PixelDisplay struct {
	Origin   image.Point
	DPI      int
	LeastDPI int
}

func (d PixelDisplay) Points(r image.Rectangle) image.Rectangle {
	at := func(origin, v int) int { return points(origin, d.LeastDPI) + points(v-origin, d.DPI) }
	min := image.Pt(at(d.Origin.X, r.Min.X), at(d.Origin.Y, r.Min.Y))
	return image.Rectangle{Min: min, Max: min.Add(image.Pt(points(r.Dx(), d.DPI), points(r.Dy(), d.DPI)))}
}

func points(px, dpi int) int {
	a, b := 2*px*96+dpi, 2*dpi
	q := a / b
	if a%b != 0 && a < 0 {
		q--
	}
	return q
}
