package car

import (
	"math"

	"github.com/LifeOfAitor/txoko/internal/canvas"
	"github.com/LifeOfAitor/txoko/internal/scene/nature"
)

// Distances, in meters.
const (
	pineEvery = 14.0 // between a pine and the next one on the same side
	pineGone  = 3.0  // closer than this a pine has left the picture
)

// drawPines plants pines along both sides of the road. Each one belongs to
// a spot on the road, so it stays there while we drive up to it. The far
// ones go first, so the near ones cover them.
func drawPines(c *canvas.Canvas, v view, seed uint64) {
	passed := int(v.travelled / pineEvery)
	last := int((v.travelled + far) / pineEvery)
	for i := last; i > passed; i-- {
		z := float64(i)*pineEvery - v.travelled
		if z < pineGone {
			continue
		}
		for _, side := range []int{-1, 1} {
			if side > 0 && nature.Noise(i, side, seed) < 0.4 {
				continue // the right side is more open
			}
			away := roadHalf + 4 + 4*nature.Noise(i, side, seed+1)
			height := 6 + 4*nature.Noise(i, side, seed+2)
			drawPine(c, v, float64(side)*away, z, height)
		}
	}
}

// drawPine draws one pine, height meters tall: a trunk and a triangle of
// branches that widens towards the ground.
//
//	 /\
//	/^^\
//	 ||
func drawPine(c *canvas.Canvas, v view, side, z, height float64) {
	// A cell is about twice as tall as it is wide, so a meter takes half as
	// many rows as columns.
	rows := int(math.Round(height * v.perMeter / 2 * near / z))
	x, foot := int(math.Floor(v.column(side, z))), int(math.Floor(v.row(z)))
	if rows < 2 {
		c.Set(x, foot, '^', canvas.InkLeafDim)
		return
	}
	c.Set(x, foot, '|', canvas.InkWoodDim)
	for r := range rows {
		y := foot - rows + r
		half := r * 2 / 3
		for dx := -half; dx < half; dx++ {
			c.Set(x+dx, y, '^', canvas.InkLeafDim)
		}
		c.Set(x-half-1, y, '/', canvas.InkLeafDark)
		c.Set(x+half, y, '\\', canvas.InkLeafDark)
	}
}
