package car

import (
	"math"

	"github.com/LifeOfAitor/txoko/internal/canvas"
	"github.com/LifeOfAitor/txoko/internal/scene/nature"
)

// sky is where the sun or the moon is. Growth moves it: the first half of
// the way is a day, from sunrise to sunset, and the second half is a night.
type sky struct {
	night bool
	x, y  float64 // the center of the sun or the moon
	high  float64 // how high the sun is, from 0 at the horizon to 1
	lamps bool    // street lamps and windows are on
	phase float64 // the moon's
}

const discRadius = 10.0

// isNight is when, along its growth, the scene is at night.
func isNight(growth float64) bool { return growth >= 0.5 }

func newSky(p picture, growth, phase float64) sky {
	s := sky{night: isNight(growth), phase: phase}
	var angle float64 // along the arc: 0 rises on the left, π sets on the right
	if s.night {
		// The night ends with the moon still up, clear of the mountains.
		angle = math.Pi * (0.08 + 0.64*(growth*2-1))
		s.lamps = true
	} else {
		angle = math.Pi * (0.04 + 0.92*growth*2)
		s.lamps = growth < 0.02 || growth > 0.46
	}
	s.high = math.Sin(angle)
	reach := min(96, (p.right()-p.left())/2-discRadius-4)
	height := min(70, max(8, horizon-p.top()-discRadius*2-2))
	s.x = p.center - math.Cos(angle)*reach
	s.y = horizon - 6 - s.high*height
	return s
}

// low reports whether the sun is close to the horizon: dawn or dusk.
func (s sky) low() bool { return !s.night && s.high < 0.45 }

func (s sky) paint(p picture, seed uint64, drift int) {
	if s.night {
		paintStars(p, seed)
		s.paintMoon(p)
		return
	}
	p.paint(s.x-discRadius, s.x+discRadius, s.y-discRadius, s.y+discRadius, func(d spot) canvas.Ink {
		if _, ok := inside(d.x, d.y, s.x, s.y, discRadius, discRadius); ok {
			return canvas.InkSun
		}
		return leave
	})
	s.paintClouds(p, drift)
}

func paintStars(p picture, seed uint64) {
	rows := p.py(horizon)
	for i := range p.dots.Width() * max(rows, 0) / 130 {
		ink := canvas.InkStarDim
		if nature.Noise(i, 2, seed) > 0.5 {
			ink = canvas.InkStar
		}
		p.dots.Set(int(nature.Noise(i, 0, seed)*float64(p.dots.Width())), int(nature.Noise(i, 1, seed)*float64(rows)), ink)
	}
}

// paintMoon draws the moon in its phase. The edge of its shadow is half an
// ellipse; the unlit part stays faintly visible, like on a real night.
func (s sky) paintMoon(p picture) {
	craters := [][3]float64{{-3.5, -3, 1.6}, {3.5, 2.5, 1.3}, {-1, 4.5, 1}}
	k := math.Cos(2 * math.Pi * s.phase)
	p.paint(s.x-discRadius, s.x+discRadius, s.y-discRadius, s.y+discRadius, func(d spot) canvas.Ink {
		if _, ok := inside(d.x, d.y, s.x, s.y, discRadius, discRadius); !ok {
			return leave
		}
		u, v := (d.x-s.x)/discRadius, (d.y-s.y)/discRadius
		edge := k * math.Sqrt(max(0, 1-v*v))
		if lit := s.phase < 0.5 && u >= edge || s.phase >= 0.5 && u <= -edge; !lit {
			return d.shade(0.35, canvas.InkMoonDark)
		}
		for _, c := range craters {
			if _, ok := inside(d.x, d.y, s.x+c[0], s.y+c[1], c[2], c[2]); ok {
				return canvas.InkNone
			}
		}
		return canvas.InkMoon
	})
}

// paintClouds lets three clouds drift by, pink when the sun is low. They
// pass behind the sun: it marks the progress, so it's always in view.
func (s sky) paintClouds(p picture, drift int) {
	ink := canvas.InkCloud
	if s.low() {
		ink = canvas.InkBlossom
	}
	span := p.right() - p.left() + 60
	for _, c := range [][3]float64{{100, 12, 1}, {160, 22, 0.8}, {24, 14, 0.6}} {
		x := p.left() - 30 + math.Mod(c[0]+float64(drift)/p.scale, span)
		y, size := c[1], c[2]
		p.paint(x-20*size, x+20*size, y-15*size, y+4*size, func(d spot) canvas.Ink {
			if _, sun := inside(d.x, d.y, s.x, s.y, discRadius+2, discRadius+2); sun {
				return leave
			}
			depth := 0.0
			for _, puff := range [][3]float64{{-11, 0, 8}, {0, -3, 11}, {11, 0, 8}} {
				r := puff[2] * size
				if in, ok := inside(d.x, d.y, x+puff[0]*size, y+puff[1]*size, r, r*0.62); ok {
					depth = max(depth, in)
				}
			}
			switch {
			case depth == 0 || d.y > y+3*size:
				return leave
			case depth < 0.25:
				return ink // the outline
			}
			return d.shade(0.12+0.4*max(0, (y+3*size-d.y)/(12*size)), ink)
		})
	}
}
