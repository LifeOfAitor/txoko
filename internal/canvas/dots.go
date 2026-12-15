package canvas

// A braille character is a grid of 2×4 dots, so drawing with them gives
// eight times the detail of plain characters.
const (
	DotsPerCol = 2
	DotsPerRow = 4
)

// brailleBlank is the braille character with no dots. Each dot adds one
// bit to it.
const brailleBlank = '⠀'

// brailleBits is the bit of each dot, by row and column within its cell.
var brailleBits = [DotsPerRow][DotsPerCol]rune{{0x01, 0x08}, {0x02, 0x10}, {0x04, 0x20}, {0x40, 0x80}}

// Dots is a fine grid of colored dots, drawn onto a canvas as braille. As
// with a canvas, out-of-bounds writes are ignored and reads are blank.
type Dots struct {
	w, h int
	inks []Ink // InkNone where there's no dot
}

// NewDots returns a blank grid that covers a canvas of cols × rows cells.
func NewDots(cols, rows int) *Dots {
	w, h := max(cols, 0)*DotsPerCol, max(rows, 0)*DotsPerRow
	return &Dots{w: w, h: h, inks: make([]Ink, w*h)}
}

// Width returns the number of dots across.
func (d *Dots) Width() int { return d.w }

// Height returns the number of dots down.
func (d *Dots) Height() int { return d.h }

// Set puts a dot at (x, y), or removes it with InkNone.
func (d *Dots) Set(x, y int, ink Ink) {
	if x >= 0 && y >= 0 && x < d.w && y < d.h {
		d.inks[y*d.w+x] = ink
	}
}

// At returns the ink of the dot at (x, y), InkNone if there isn't one.
func (d *Dots) At(x, y int) Ink {
	if x < 0 || y < 0 || x >= d.w || y >= d.h {
		return InkNone
	}
	return d.inks[y*d.w+x]
}

// Clone returns a copy that can change on its own.
func (d *Dots) Clone() *Dots {
	return &Dots{w: d.w, h: d.h, inks: append([]Ink(nil), d.inks...)}
}

// Draw writes the dots onto c. A cell can only have one ink, so it takes
// the one most of its dots have. Cells without dots are left as they were.
func (d *Dots) Draw(c *Canvas) {
	for y := range c.Height() {
		for x := range c.Width() {
			if r, ink := d.cell(x, y); ink != InkNone {
				c.Set(x, y, r, ink)
			}
		}
	}
}

func (d *Dots) cell(x, y int) (rune, Ink) {
	var count [InkCount]int
	r, best := brailleBlank, InkNone
	for dy := range DotsPerRow {
		for dx := range DotsPerCol {
			ink := d.At(x*DotsPerCol+dx, y*DotsPerRow+dy)
			if ink == InkNone {
				continue
			}
			r |= brailleBits[dy][dx]
			count[ink]++
			if count[ink] > count[best] {
				best = ink
			}
		}
	}
	return r, best
}
