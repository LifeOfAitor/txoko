package car

import (
	"math"

	"github.com/LifeOfAitor/txoko/internal/canvas"
)

// lamps are the street lamps, on the right of the road: the height at
// which they stand, and how tall and long they look from here.
var lamps = []struct{ foot, tall, arm float64 }{
	{60, 19, 6},
	{92, 66, 20},
}

func paintLamps(p picture, s sky) {
	for _, l := range lamps {
		pole := roadMiddle(l.foot) + roadHalf(l.foot) + 4 + 3*closeness(l.foot)
		top, head := l.foot-l.tall, pole-l.arm
		if s.lamps {
			paintLampLight(p, head, l.foot+1, l.arm*1.9)
		}
		gray := func(spot) canvas.Ink { return canvas.InkRock }
		p.paint(pole, pole+l.arm/20, top, l.foot, gray)
		p.paint(head, pole, top-3, top, func(d spot) canvas.Ink {
			arch := top - 2*math.Sin((d.x-head)/l.arm*math.Pi)
			if math.Abs(d.y-arch) < p.line(1)/2 {
				return canvas.InkRock
			}
			return leave
		})
		p.paint(head-l.arm*0.15, head+l.arm*0.15, top, top+l.arm*0.08, func(spot) canvas.Ink {
			if s.lamps {
				return canvas.InkLamp
			}
			return canvas.InkRock
		})
	}
}

// paintLampLight draws a warm pool of light on the ground below a lamp. It
// only shows on empty places, the road and the grass: what stands in the
// light keeps its own color.
func paintLampLight(p picture, head, foot, reach float64) {
	p.paint(head-reach, head+reach, foot-reach*0.26, foot+reach*0.26, func(d spot) canvas.Ink {
		depth, ok := inside(d.x, d.y, head, foot, reach, reach*0.26)
		if !ok || isSea(d.x, d.y) || d.shade(0.5*depth, canvas.InkLamp) == canvas.InkNone {
			return leave
		}
		switch p.dots.At(d.px, d.py) {
		case canvas.InkNone, canvas.InkRockDim, canvas.InkGrass, canvas.InkAutumnGold, canvas.InkSnow:
			return canvas.InkLamp
		}
		return leave
	})
}

// litByLamp reports whether leaves at that place catch the near lamp's
// light.
func litByLamp(x, y float64) bool {
	_, ok := inside(x, y, 124, 56, 38, 34)
	return ok
}

// paintTreeShadow lays a tree's shadow on the ground. The lower the sun,
// the longer it gets, always pointing away from it.
func paintTreeShadow(p picture, s sky, t tree) {
	away := min(1, max(-1, (t.footX-s.x)/80))
	length := min(100, max(-100, away*t.tall*0.45/max(s.high, 0.18)))
	endX, endY := t.footX+length, t.footY+t.tall*0.09
	crown, flat := t.wide*(0.36+0.1*math.Abs(away)), t.wide*0.08
	p.paint(min(t.footX, endX)-crown, max(t.footX, endX)+crown, t.footY-flat, sheetH, func(d spot) canvas.Ink {
		_, ok := inside(d.x, d.y, endX, endY, crown, flat)
		if !ok {
			// The trunk's shadow joins the foot and the crown's shadow.
			along := (d.x - t.footX) / (endX - t.footX)
			ok = along >= 0 && along <= 1 && math.Abs(d.y-t.footY-along*(endY-t.footY)) < 1.3
		}
		if !ok || isSea(d.x, d.y) {
			return leave
		}
		return d.shade(0.7, canvas.InkRockDim)
	})
}
