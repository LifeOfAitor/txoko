package car

import (
	"math"
	"testing"

	"github.com/LifeOfAitor/txoko/internal/canvas"
	"github.com/LifeOfAitor/txoko/internal/scene"
	"github.com/LifeOfAitor/txoko/internal/testutil/golden"
)

const testSeed = 7

func render(w, h, frame int) *canvas.Canvas {
	c := canvas.New(w, h)
	Scene{}.Draw(c, testSeed, scene.State{Frame: frame})
	return c
}

func TestGolden(t *testing.T) {
	golden.Assert(t, "left_bend", render(76, 22, 0).String())
	golden.Assert(t, "right_bend", render(76, 22, 60).String())
	golden.Assert(t, "narrow", render(32, 20, 0).String())
}

func TestName(t *testing.T) {
	if name := (Scene{}).Name(); name != "car" {
		t.Errorf("Name() = %q", name)
	}
}

// TestPerspective: the lower on screen, the closer the ground is. The
// bottom is near meters away, and row undoes distance.
func TestPerspective(t *testing.T) {
	v := newView(76, 22, 0)
	if d := v.distance(22); math.Abs(d-near) > 1e-9 {
		t.Errorf("the bottom of the picture is %v m away, want %v", d, near)
	}
	if d := v.distance(v.horizon); d != far {
		t.Errorf("the horizon is %v m away, want %v", d, far)
	}
	for y := v.horizon + 1; y < 22; y++ {
		if v.distance(y+1) >= v.distance(y) {
			t.Errorf("row %v should be closer than the one above it", y+1)
		}
		if got := v.row(v.distance(y)); math.Abs(got-y) > 1e-9 {
			t.Errorf("row(distance(%v)) = %v", y, got)
		}
	}
}

// TestRoadNarrows: the road looks narrower the farther it is, bends or not.
func TestRoadNarrows(t *testing.T) {
	v := newView(76, 22, 60)
	width := func(z float64) float64 { return v.column(roadHalf, z) - v.column(-roadHalf, z) }
	for z := near; z < far; z++ {
		if width(z+1) >= width(z) {
			t.Fatalf("at %v m the road looks wider than at %v m", z+1, z)
		}
	}
}

// TestRoadStartsStraight: wherever we are, our lane leaves from about the
// middle of the picture (within 5% of its width), and the bends only show
// in the distance.
func TestRoadStartsStraight(t *testing.T) {
	left, right := false, false
	for frame := range 600 {
		v := newView(100, 22, frame)
		if off := math.Abs(v.column(lane, near) - v.center); off > 5 {
			t.Fatalf("frame %d: our lane starts %v columns off", frame, off)
		}
		left = left || v.bend(60) < -5
		right = right || v.bend(60) > 5
	}
	if !left || !right {
		t.Errorf("the road should bend both ways: left %v, right %v", left, right)
	}
}

// TestSlope: slope is the derivative of curve, or the road would jump
// sideways as it bends.
func TestSlope(t *testing.T) {
	const step = 1e-4
	for d := 0.0; d < 1000; d += 7 {
		if want := (curve(d+step) - curve(d-step)) / (2 * step); math.Abs(slope(d)-want) > 1e-5 {
			t.Fatalf("slope(%v) = %v, want %v", d, slope(d), want)
		}
	}
}

// count is how many cells of a canvas have the given ink.
func count(c *canvas.Canvas, ink canvas.Ink) int {
	n := 0
	for y := range c.Height() {
		for _, cell := range c.Row(y) {
			if cell.Ink == ink {
				n++
			}
		}
	}
	return n
}

// TestPinesComeCloser: a pine grows as we drive up to it, and hides what's
// behind it.
func TestPinesComeCloser(t *testing.T) {
	prev := 0
	for _, z := range []float64{100, 50, 25, 12} {
		c := canvas.New(200, 60)
		drawPine(c, newView(200, 60, 0), lane, z, 8) // straight ahead, in full view
		size := count(c, canvas.InkLeafDim) + count(c, canvas.InkLeafDark)
		if size <= prev {
			t.Errorf("at %v m the pine takes %d cells, no more than farther away (%d)", z, size, prev)
		}
		prev = size
	}
}

// TestItMoves: the picture changes from one frame to the next, and the
// same frame always looks the same.
func TestItMoves(t *testing.T) {
	if render(76, 22, 10).String() == render(76, 22, 11).String() {
		t.Error("the road should move")
	}
	if a, b := render(76, 22, 10).String(), render(76, 22, 10).String(); a != b {
		t.Error("the same frame drew two different roads")
	}
}

func TestAnySizeIsSafe(_ *testing.T) {
	for w := 0; w < 160; w += 3 {
		for h := range 50 {
			render(w, h, w*h)
		}
	}
}
