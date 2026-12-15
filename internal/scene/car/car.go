// Package car draws a mountain road seen from behind a car, on its right
// lane. It's a prototype: the road bends and runs towards you, with pines
// on both sides, but there's no car, sky or growth yet.
package car

import (
	"math"

	"github.com/LifeOfAitor/txoko/internal/canvas"
	"github.com/LifeOfAitor/txoko/internal/scene"
)

// Distances, in meters. Sideways they're measured from the center line:
// negative to the left, positive to the right.
const (
	near       = 6.0   // how far ahead the bottom row of the picture is
	far        = 120.0 // nothing beyond this is drawn
	speed      = 1.2   // meters per animation frame: 12 m/s at 10 frames/s
	roadHalf   = 3.6   // from the center line to each edge
	lane       = 1.8   // where the camera is: the middle of the right lane
	dashPeriod = 8.0   // from the start of one center dash to the next
	dashLength = 4.0
	dashBlur   = 40.0 // farther than this the dashes run together
)

// Scene exposes the road through the scene.Scene interface.
type Scene struct{}

// Name implements scene.Scene.
func (Scene) Name() string { return "car" }

// Draw implements scene.Scene.
func (Scene) Draw(c *canvas.Canvas, seed uint64, s scene.State) { Draw(c, seed, s) }

// view is the camera: it turns places on the road into places on screen.
type view struct {
	center    float64 // the column straight ahead
	horizon   float64 // the row where the road vanishes
	rows      float64 // rows of ground below the horizon
	perMeter  float64 // columns a meter takes at the bottom of the picture
	travelled float64 // meters driven so far
}

func newView(w, h, frame int) view {
	horizon := h * 2 / 5
	return view{
		center:    float64(w) / 2,
		horizon:   float64(horizon),
		rows:      float64(h - horizon),
		perMeter:  float64(w) * 0.117,
		travelled: float64(frame) * speed,
	}
}

// distance is how many meters ahead the ground seen at height y is. It's
// the perspective division turned around: halfway down to the bottom of
// the picture is twice as far as the bottom.
func (v view) distance(y float64) float64 {
	if y <= v.horizon {
		return far
	}
	return min(far, near*v.rows/(y-v.horizon))
}

// row is the height at which the ground z meters ahead is seen.
func (v view) row(z float64) float64 { return v.horizon + near*v.rows/z }

// column is where a point z meters ahead and side meters from the center
// line is seen. Dividing by the distance brings everything together far
// away.
func (v view) column(side, z float64) float64 {
	return v.center + (side-lane+v.bend(z))*v.perMeter*near/z
}

// bend is how many meters the road has drifted sideways z meters ahead. We
// always look along the road, so its position and slope right here are
// taken away: it leaves the camera straight and turns in the distance.
func (v view) bend(z float64) float64 {
	return curve(v.travelled+z) - curve(v.travelled) - z*slope(v.travelled)
}

// curve is the road's path: two waves of different length, so the turns
// don't repeat in an obvious way. slope is how fast it drifts sideways.
func curve(d float64) float64 {
	return 36*math.Sin(d*0.013) + 18*math.Sin(d*0.029+1.3)
}

func slope(d float64) float64 {
	return 36*0.013*math.Cos(d*0.013) + 18*0.029*math.Cos(d*0.029+1.3)
}

// Draw paints the road onto c, replacing whatever was there.
func Draw(c *canvas.Canvas, seed uint64, s scene.State) {
	c.Clear()
	w, h := c.Width(), c.Height()
	if w < 12 || h < 6 {
		return
	}
	v := newView(w, h, s.Frame)
	for x := range w {
		c.Set(x, int(v.horizon)-1, '_', canvas.InkRockDim)
	}
	for y := int(v.horizon); y < h; y++ {
		drawLine(c, v, y, -roadHalf, canvas.InkRock)
		drawLine(c, v, y, roadHalf, canvas.InkRock)
		drawCenter(c, v, y)
	}
	drawPines(c, v, seed)
}

// drawLine draws, in row y, the line painted side meters from the center.
// It can cross several columns within one row, so it's a slash plus the
// underscores that join it to the row below:
//
//	  /   \
//	__/     \__
func drawLine(c *canvas.Canvas, v view, y int, side float64, ink canvas.Ink) {
	top := v.column(side, v.distance(float64(y)))
	bottom := v.column(side, v.distance(float64(y+1)))
	from, to := int(math.Floor(top)), int(math.Floor(bottom))
	switch {
	case math.Abs(bottom-top) < 0.4:
		c.Set(from, y, '|', ink)
	case bottom < top:
		c.Set(from, y, '/', ink)
		for x := to + 1; x < from; x++ {
			c.Set(x, y, '_', ink)
		}
	default:
		c.Set(from, y, '\\', ink)
		for x := from + 1; x < to; x++ {
			c.Set(x, y, '_', ink)
		}
	}
}

// drawCenter draws the dashed center line in row y. Far away a row covers
// several dashes at once, so they blur into a steady dotted line.
func drawCenter(c *canvas.Canvas, v view, y int) {
	z := v.distance(float64(y) + 0.5)
	if z > dashBlur {
		c.SetIfEmpty(int(math.Floor(v.column(0, z))), y, '.', canvas.InkRockDim)
		return
	}
	if math.Mod(v.travelled+z, dashPeriod) < dashLength {
		drawLine(c, v, y, 0, canvas.InkPetalYellow)
	}
}
