package canvas

import "testing"

func TestDotsDraw(t *testing.T) {
	d := NewDots(3, 1)
	if d.Width() != 6 || d.Height() != 4 {
		t.Fatalf("3×1 cells are %d×%d dots", d.Width(), d.Height())
	}
	d.Set(0, 0, InkLeaf) // first cell: its two opposite corners
	d.Set(1, 3, InkLeaf)
	d.Set(2, 0, InkWater) // second cell: full, mostly leaf
	for y := range 4 {
		for x := 2; x < 4; x++ {
			if d.At(x, y) == InkNone {
				d.Set(x, y, InkLeaf)
			}
		}
	}
	c := New(3, 2)
	c.Set(2, 0, 'x', InkRock)
	d.Draw(c)
	for x, want := range []Cell{{Rune: '⢁', Ink: InkLeaf}, {Rune: '⣿', Ink: InkLeaf}, {Rune: 'x', Ink: InkRock}} {
		if got := c.At(x, 0); got != want {
			t.Errorf("cell %d = %q ink %d, want %q ink %d", x, got.Rune, got.Ink, want.Rune, want.Ink)
		}
	}
	if !c.IsEmpty(0, 1) {
		t.Error("cells beyond the dots stay blank")
	}
}

func TestDotsBounds(t *testing.T) {
	d := NewDots(1, 1)
	for _, p := range [][2]int{{-1, 0}, {0, -1}, {2, 0}, {0, 4}} {
		d.Set(p[0], p[1], InkLeaf)
		if d.At(p[0], p[1]) != InkNone {
			t.Errorf("%v is out of bounds", p)
		}
	}
	if NewDots(-1, -1).Width() != 0 {
		t.Error("negative sizes are treated as zero")
	}
}

func TestDotsClone(t *testing.T) {
	d := NewDots(1, 1)
	d.Set(0, 0, InkLeaf)
	copied := d.Clone()
	copied.Set(0, 0, InkNone)
	if d.At(0, 0) != InkLeaf {
		t.Error("changing the copy changed the original")
	}
}
