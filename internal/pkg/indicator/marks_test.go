package indicator

import (
	"image"
	"image/color"
	"testing"
)

var dotColor = color.NRGBA{0x8f, 0xce, 0xf3, 0xff}

// newSource draws 4x3 dots with half transparent sides at the given columns
func newSource(width int, background color.NRGBA, dots ...int) *image.NRGBA {
	source := image.NewNRGBA(image.Rect(0, 0, width, 5))
	for x := range width {
		for y := range 5 {
			source.SetNRGBA(x, y, background)
		}
	}
	for _, dot := range dots {
		for x := range 4 {
			for y := 1; y < 4; y++ {
				pixel := dotColor
				if x == 0 || x == 3 {
					pixel.A = 0x80
				}
				source.SetNRGBA(dot+x, y, pixel)
			}
		}
	}
	return source
}

// middleRow shows a row of pixels as text: "#" solid, "+" side, "." background
func middleRow(img *image.NRGBA, background color.NRGBA) string {
	row := ""
	for x := range img.Bounds().Dx() {
		switch pixel := img.NRGBAAt(x, 2); {
		case pixel == background:
			row += "."
		case pixel == dotColor:
			row += "#"
		default:
			row += "+"
		}
	}
	return row
}

func TestDrawMarks(t *testing.T) {
	transparent := color.NRGBA{}
	black := color.NRGBA{A: 0xff}

	tests := []struct {
		name         string
		source       *image.NRGBA
		background   color.NRGBA
		dots, dashes int
		want         string
	}{
		{"dash", newSource(20, transparent, 8), transparent, 0, 1, "......+######+......"},
		{"dot and dash", newSource(20, transparent, 8), transparent, 1, 1, "...+##+..+######+..."},
		{"wider than the image", newSource(20, transparent, 8), transparent, 0, 3, "+######+..+######+..+######+"},
		{"first of several dots", newSource(20, transparent, 2, 8, 14), transparent, 0, 1, "......+######+......"},
		{"opaque background", newSource(20, black, 8), black, 0, 1, "......+######+......"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := drawMarks(test.source, test.dots, test.dashes)
			if got := middleRow(result, test.background); got != test.want {
				t.Errorf("got  %s\nwant %s", got, test.want)
			}
			if got := result.Bounds().Dy(); got != 5 {
				t.Errorf("height changed to %d", got)
			}
			if got := result.NRGBAAt(result.Bounds().Dx()/2, 0); got != test.background {
				t.Errorf("mark is thicker than the dot: %v", got)
			}
		})
	}
}

func TestDrawMarksWithoutShape(t *testing.T) {
	// Must not panic for an empty image
	drawMarks(image.NewNRGBA(image.Rect(0, 0, 20, 4)), 1, 1)
}

func TestCountMarks(t *testing.T) {
	standard := []IndicatorFile{{Number: 0}, {Number: 1}, {Number: 2}, {Number: 3}}
	minimal := []IndicatorFile{{Number: 0}, {Number: 1}}
	large := []IndicatorFile{{Number: 0}, {Number: 1}, {Number: 5}}

	tests := []struct {
		name                 string
		instances, minimized int
		files                []IndicatorFile
		dots, dashes         int
	}{
		{"one minimized", 1, 1, standard, 0, 1},
		{"one of three", 3, 1, standard, 2, 1},
		{"minimal theme", 2, 1, minimal, 1, 1},
		{"more than the theme shows", 6, 1, standard, 2, 1},
		{"keeps a dot", 6, 5, standard, 1, 2},
		{"all minimized", 6, 6, standard, 0, 3},
		{"larger theme", 5, 2, large, 3, 2},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dots, dashes := countMarks(test.instances, test.minimized, test.files)
			if dots != test.dots || dashes != test.dashes {
				t.Errorf("got %d dots and %d dashes, want %d and %d", dots, dashes, test.dots, test.dashes)
			}
		})
	}
}
