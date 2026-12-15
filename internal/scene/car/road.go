package car

import (
	"math"

	"github.com/LifeOfAitor/txoko/internal/canvas"
	"github.com/LifeOfAitor/txoko/internal/scene/nature"
)

// closeness goes from 0 at the horizon to 1 at the bottom of the sheet.
// Things at that height are drawn that much bigger: it's the perspective.
func closeness(y float64) float64 { return min(1, max(0, (y-horizon)/(sheetH-horizon))) }

// roadMiddle and roadHalf are the road's center and half its width at
// height y. It leaves straight ahead and bends to the right far away.
func roadMiddle(y float64) float64 { return 100 + 56*math.Pow(1-closeness(y), 2.3) }
func roadHalf(y float64) float64   { return 1.5 + 52*closeness(y) }

func paintAsphalt(p picture, seed uint64) {
	p.paint(p.left(), p.right(), horizon, sheetH, func(d spot) canvas.Ink {
		if math.Abs(d.x-roadMiddle(d.y)) > roadHalf(d.y) {
			return leave
		}
		return d.shade(0.04+0.05*nature.Noise(d.px, d.py, seed), canvas.InkRockDim)
	})
}

func paintRoadEdges(p picture) {
	p.paint(p.left(), p.right(), horizon, sheetH, func(d spot) canvas.Ink {
		side := math.Abs(d.x - roadMiddle(d.y))
		if half := roadHalf(d.y); side <= half && side > half-p.line(0.7+1.6*closeness(d.y)) {
			return canvas.InkPot
		}
		return leave
	})
}

// paintCenterLine draws the dashes of the center line, the only part of
// the road that moves: slowly, so the scene stays calm.
func paintCenterLine(p picture, frame int) {
	p.paint(roadMiddle(sheetH), roadMiddle(horizon), horizon+5, sheetH, func(d spot) canvas.Ink {
		near := closeness(d.y)
		if math.Abs(d.x-roadMiddle(d.y)) > p.line(0.7+2.6*near)/2 {
			return leave
		}
		// The inverse of the closeness is the distance: far dashes look
		// short and close together.
		along := 1.5/(near+0.04) + float64(frame)*0.05
		if math.Mod(along, 2) < 1.1 {
			return canvas.InkPetalYellow
		}
		return canvas.InkNone
	})
}

// paintGuardrail runs a crash barrier along the side of the sea.
func paintGuardrail(p picture) {
	at := func(y float64) (x, tall float64) {
		near := closeness(y)
		return roadMiddle(y) - roadHalf(y) - 3 - 8*near, 2 + 11*near
	}
	for py := p.py(horizon + 2); py < p.dots.Height(); py++ {
		x, tall := at(p.y(py))
		thick := p.line(0.6 + 1.4*closeness(p.y(py)))
		p.paint(x, x+p.line(2), p.y(py)-tall, p.y(py)-tall+thick, func(spot) canvas.Ink { return canvas.InkRock })
	}
	for y := horizon + 4; y < sheetH; y += 3 + 17*closeness(y) {
		x, tall := at(y)
		p.paint(x, x+2*closeness(y), y-tall, y, func(spot) canvas.Ink { return canvas.InkRock })
	}
}
