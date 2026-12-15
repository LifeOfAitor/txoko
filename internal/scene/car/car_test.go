package car

import (
	"math"
	"testing"

	"github.com/LifeOfAitor/txoko/internal/canvas"
	"github.com/LifeOfAitor/txoko/internal/scene"
	"github.com/LifeOfAitor/txoko/internal/testutil/golden"
)

func render(w, h int) *canvas.Canvas {
	c := canvas.New(w, h)
	Scene{}.Draw(c, 1, scene.State{})
	return c
}

func TestGolden(t *testing.T) {
	golden.Assert(t, "wide", render(72, 20).String())
	golden.Assert(t, "narrow", render(32, 20).String())
}

func TestName(t *testing.T) {
	if name := (Scene{}).Name(); name != "car" {
		t.Errorf("Name() = %q", name)
	}
}

// TestPerspective: the lower on screen, the closer the ground is and the
// wider the road looks; at the bottom it's exactly near meters away.
func TestPerspective(t *testing.T) {
	v := newView(72, 20)
	if d := v.distance(20); math.Abs(d-near) > 1e-9 {
		t.Errorf("the bottom of the picture is %v m away, want %v", d, near)
	}
	for y := v.horizon + 1; y < 20; y++ {
		if v.distance(float64(y+1)) >= v.distance(float64(y)) {
			t.Errorf("row %d should be closer than the one above it", y+1)
		}
		if v.edge(float64(y+1)) <= v.edge(float64(y)) {
			t.Errorf("the road should be wider at row %d than above it", y+1)
		}
	}
}

// TestEdgesOnEveryRow: both edges run unbroken from the horizon to the
// bottom, and nothing is drawn in the sky.
func TestEdgesOnEveryRow(t *testing.T) {
	c := render(72, 20)
	horizon := newView(72, 20).horizon
	for y := range c.Height() {
		count := map[rune]int{}
		for _, cell := range c.Row(y) {
			count[cell.Rune]++
		}
		if y >= horizon && (count['/'] != 1 || count['\\'] != 1) {
			t.Errorf("row %d has %d left and %d right edges", y, count['/'], count['\\'])
		}
		if y < horizon-1 && count[' '] != c.Width() {
			t.Errorf("row %d of the sky should be empty", y)
		}
	}
}

func TestAnySizeIsSafe(_ *testing.T) {
	for w := range 90 {
		for h := range 40 {
			render(w, h)
		}
	}
}
