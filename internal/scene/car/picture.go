package car

import (
	"math"

	"github.com/LifeOfAitor/txoko/internal/canvas"
)

// The scene is designed on a sheet of 192×120 dots, the size of a 96×30
// canvas. Every position in this package is a place on that sheet; a
// picture scales it to the canvas at hand. The sheet's bottom is always the
// canvas's bottom: taller canvases get more sky, wider ones more land.
const (
	sheetW  = 192.0
	sheetH  = 120.0
	horizon = 52.0 // the row where the land and the sea meet the mountains
)

// Limits for the scale, so narrow panes crop the sides of the sheet instead
// of turning the car into a smudge, and big ones don't blow the dots up too
// much.
const (
	minScale = 0.55
	maxScale = 1.5
)

// leave tells paint to keep whatever was already there.
const leave = canvas.InkCount

// picture is a grid of dots that understands places on the sheet.
type picture struct {
	dots   *canvas.Dots
	scale  float64 // dots per sheet unit
	center float64 // the sheet column in the middle of the canvas
}

func newPicture(cols, rows int) picture {
	p := picture{dots: canvas.NewDots(cols, rows)}
	w, h := float64(p.dots.Width()), float64(p.dots.Height())
	fits := h / sheetH // the whole height always shows, sky included
	p.scale = min(max(min(w/sheetW, fits), min(minScale, fits)), maxScale)
	// A narrow canvas looks a little to the right, where the car is.
	p.center = sheetW/2 + 12*min(1, max(0, (sheetW-w/p.scale)/76))
	return p
}

// x and y are the sheet place of a dot; px and py go the other way.
func (p picture) x(px int) float64 {
	return p.center + (float64(px)+0.5-float64(p.dots.Width())/2)/p.scale
}

func (p picture) y(py int) float64 {
	return sheetH - (float64(p.dots.Height()-py)-0.5)/p.scale
}

func (p picture) px(x float64) int {
	return int(math.Floor((x-p.center)*p.scale + float64(p.dots.Width())/2))
}

func (p picture) py(y float64) int {
	return int(math.Floor((y-sheetH)*p.scale + float64(p.dots.Height())))
}

// top, left and right are the sheet places at the canvas's borders.
func (p picture) top() float64   { return p.y(0) }
func (p picture) left() float64  { return p.x(0) }
func (p picture) right() float64 { return p.x(p.dots.Width() - 1) }

// line is the thickness that comes out exactly one dot wide, or wider if
// the sheet asks for it.
func (p picture) line(width float64) float64 { return max(width, 1/p.scale) }

// spot is a dot being painted: its place on the sheet and on the grid.
type spot struct {
	x, y   float64
	px, py int
}

// bayer is the order in which the dots of an 8×8 tile light up as a shade
// gets stronger. It spreads them evenly, so few colors still make soft
// shades. The technique is called ordered dithering.
var bayer = [8][8]uint8{
	{0, 32, 8, 40, 2, 34, 10, 42},
	{48, 16, 56, 24, 50, 18, 58, 26},
	{12, 44, 4, 36, 14, 46, 6, 38},
	{60, 28, 52, 20, 62, 30, 54, 22},
	{3, 35, 11, 43, 1, 33, 9, 41},
	{51, 19, 59, 27, 49, 17, 57, 25},
	{15, 47, 7, 39, 13, 45, 5, 37},
	{63, 31, 55, 23, 61, 29, 53, 21},
}

// shade is ink where a tone of the given strength (0 to 1) has a dot, and
// nothing between its dots.
func (s spot) shade(strength float64, ink canvas.Ink) canvas.Ink {
	if strength > (float64(bayer[s.py%8][s.px%8])+0.5)/64 {
		return ink
	}
	return canvas.InkNone
}

// paint calls f for every dot within a rectangle of the sheet and puts the
// ink it returns: InkNone removes the dot, leave doesn't touch it.
func (p picture) paint(x0, x1, y0, y1 float64, f func(s spot) canvas.Ink) {
	for py := max(0, p.py(y0)); py <= min(p.dots.Height()-1, p.py(y1)); py++ {
		for px := max(0, p.px(x0)); px <= min(p.dots.Width()-1, p.px(x1)); px++ {
			if ink := f(spot{x: p.x(px), y: p.y(py), px: px, py: py}); ink != leave {
				p.dots.Set(px, py, ink)
			}
		}
	}
}

// inside reports whether (x, y) is in the ellipse centered on (cx, cy), and
// how deep: 1 at the center, 0 at the edge.
func inside(x, y, cx, cy, rx, ry float64) (depth float64, ok bool) {
	dx, dy := (x-cx)/rx, (y-cy)/ry
	depth = 1 - dx*dx - dy*dy
	return depth, depth > 0
}
