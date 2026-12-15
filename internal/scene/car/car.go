// Package car draws a mountain road seen from behind a car. It's a
// prototype: for now the road is straight and nothing moves.
package car

import (
	"math"

	"github.com/LifeOfAitor/txoko/internal/canvas"
	"github.com/LifeOfAitor/txoko/internal/scene"
)

// Distances along the road, in meters.
const (
	near       = 6.0 // how far ahead the bottom row of the picture is
	dashPeriod = 8.0 // from the start of one center dash to the next
	dashLength = 4.0
)

// Scene exposes the road through the scene.Scene interface.
type Scene struct{}

// Name implements scene.Scene.
func (Scene) Name() string { return "car" }

// Draw implements scene.Scene.
func (Scene) Draw(c *canvas.Canvas, _ uint64, _ scene.State) { Draw(c) }

// view is the camera: it turns places on the road into places on screen.
type view struct {
	center  float64 // the column the road runs towards
	horizon int     // the row where the road vanishes
	rows    float64 // rows of ground below the horizon
	half    float64 // half the road's width at the bottom, in columns
}

func newView(w, h int) view {
	horizon := h * 2 / 5
	return view{
		center:  float64(w) / 2,
		horizon: horizon,
		rows:    float64(h - horizon),
		half:    float64(w) * 0.42,
	}
}

// distance is how many meters ahead the ground seen at height y is. It's
// the perspective division turned around: halfway down to the bottom of
// the picture is twice as far as the bottom.
func (v view) distance(y float64) float64 {
	return near * v.rows / (y - float64(v.horizon))
}

// edge is how many columns from the center the road's edge is at height y.
// Dividing by the distance is what brings both edges together far away.
func (v view) edge(y float64) float64 {
	return v.half * near / v.distance(y)
}

// Draw paints the road onto c, replacing whatever was there.
func Draw(c *canvas.Canvas) {
	c.Clear()
	w, h := c.Width(), c.Height()
	if w < 12 || h < 6 {
		return
	}
	v := newView(w, h)
	for x := range w {
		c.Set(x, v.horizon-1, '_', canvas.InkRockDim)
	}
	for y := v.horizon; y < h; y++ {
		drawEdges(c, v, y)
		drawDash(c, v, y)
	}
}

// drawEdges draws both edges of the road in row y. An edge can cross
// several columns within one row, so it's a slash plus the underscores that
// join it to the row below:
//
//	  /   \
//	__/     \__
func drawEdges(c *canvas.Canvas, v view, y int) {
	// The top of the first row is the horizon itself, where both edges meet.
	top := 0.0
	if y > v.horizon {
		top = v.edge(float64(y))
	}
	inner, outer := int(top), int(v.edge(float64(y+1)))
	left, right := int(math.Ceil(v.center))-1, int(v.center)
	c.Set(left-inner, y, '/', canvas.InkRock)
	c.Set(right+inner, y, '\\', canvas.InkRock)
	for d := inner + 1; d < outer; d++ {
		c.Set(left-d, y, '_', canvas.InkRock)
		c.Set(right+d, y, '_', canvas.InkRock)
	}
}

// drawDash draws the center line in row y, if a dash is painted there.
func drawDash(c *canvas.Canvas, v view, y int) {
	if math.Mod(v.distance(float64(y)+0.5), dashPeriod) < dashLength {
		c.SetIfEmpty(int(v.center), y, '|', canvas.InkPetalYellow)
	}
}
