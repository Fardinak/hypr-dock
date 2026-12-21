package indicator

import (
	"image"
	"image/draw"
)

// defaultMarks is the number of windows a standard theme can show
const defaultMarks = 3

// countMarks limits the marks to what the theme can show. If there are more windows,
// it keeps at least one dot as long as not all of them are minimized
func countMarks(instances int, minimized int, files []IndicatorFile) (dots int, dashes int) {
	marks := min(instances, max(defaultMarks, files[len(files)-1].Number))
	dashes = min(minimized, marks)
	if minimized < instances {
		dashes = min(dashes, marks-1)
	}
	return marks - dashes, dashes
}

// drawMarks takes the dot from a theme image and draws a row of dots and dashes with it.
// A dash is the dot stretched in the middle, so it has the same color and thickness
func drawMarks(source *image.NRGBA, dots int, dashes int) *image.NRGBA {
	size := source.Bounds().Size()
	dot := findDot(source)
	dotWidth := dot.Dx()
	dashWidth := dotWidth * 2
	gap := max(1, dotWidth/2)

	row := dots*dotWidth + dashes*dashWidth + (dots+dashes-1)*gap
	width := max(size.X, row)
	result := image.NewNRGBA(image.Rect(0, 0, width, size.Y))
	draw.Draw(result, result.Bounds(), image.NewUniform(source.At(0, 0)), image.Point{}, draw.Src)

	x := (width - row) / 2
	copyColumns := func(from int, count int) {
		draw.Draw(result, image.Rect(x, 0, x+count, size.Y), source, image.Pt(from, 0), draw.Src)
		x += count
	}

	for i := range dots + dashes {
		if i > 0 {
			x += gap
		}
		if i < dots {
			copyColumns(dot.Min.X, dotWidth)
			continue
		}

		half := dotWidth / 2
		copyColumns(dot.Min.X, half)
		for range dashWidth - dotWidth {
			copyColumns(dot.Min.X+half, 1)
		}
		copyColumns(dot.Min.X+half, dotWidth-half)
	}

	return result
}

// findDot returns the columns of the first shape in the image. Everything that
// differs from the top left pixel is a shape; without one, it is the whole image
func findDot(source *image.NRGBA) image.Rectangle {
	bounds := source.Bounds()
	background := source.NRGBAAt(0, 0)
	isEmpty := func(x int) bool {
		for y := range bounds.Dy() {
			pixel := source.NRGBAAt(x, y)
			if pixel != background && (pixel.A != 0 || background.A != 0) {
				return false
			}
		}
		return true
	}

	start := 0
	for start < bounds.Dx() && isEmpty(start) {
		start++
	}
	if start == bounds.Dx() {
		return bounds
	}

	end := start
	for end < bounds.Dx() && !isEmpty(end) {
		end++
	}
	return image.Rect(start, 0, end, bounds.Dy())
}
