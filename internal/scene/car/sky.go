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
		// The night ends with the moon still up, close to setting.
		angle = math.Pi * (0.08 + 0.78*(growth*2-1))
		s.lamps = true
	} else {
		angle = math.Pi * (0.06 + 0.86*growth*2)
		s.lamps = growth < 0.02 || growth > 0.46
	}
	s.high = math.Sin(angle)
	reach := min(96, (p.right()-p.left())/2-discRadius-4)
	height := arcHeight(horizon - p.top() - discRadius*2 - 2)
	s.x = p.center - math.Cos(angle)*reach
	s.y = horizon - 6 - s.high*height
	return s
}

// arcHeight is how high the sun and the moon climb, given the room above
// the horizon. They use all of it up to a point. In a tall canvas they take
// about two thirds of the rest: enough to fill the sky, without leaving
// the landscape behind.
func arcHeight(room float64) float64 {
	const usual = 40.0
	if room > usual {
		return usual + (room-usual)*0.65
	}
	return max(8, room)
}

// low reports whether the sun is close to the horizon: dawn or dusk.
func (s sky) low() bool { return !s.night && s.high < 0.7 }

// sunInk is the color of the sun at height y. It's white-yellow when high,
// golden lower down, and orange with a violet lower edge near the horizon,
// because the light crosses more air and loses its blue.
func (s sky) sunInk(y float64) canvas.Ink {
	switch {
	case s.high > 0.92:
		return canvas.InkSun
	case !s.low():
		return canvas.InkSunGold
	case y > s.y+discRadius*(1.6*s.high-0.4):
		return canvas.InkSunViolet
	}
	return canvas.InkSunOrange
}

func (s sky) paint(p picture, seed uint64) {
	if s.night {
		paintStars(p, seed)
		s.paintMoon(p)
		return
	}
	if s.low() {
		s.paintTwilight(p, seed)
	}
	p.paint(s.x-discRadius, s.x+discRadius, s.y-discRadius, s.y+discRadius, func(d spot) canvas.Ink {
		if _, ok := inside(d.x, d.y, s.x, s.y, discRadius, discRadius); ok {
			return s.sunInk(d.y)
		}
		return leave
	})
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

// paintTwilight colors the sky around a low sun with a few long streaks:
// orange close to the horizon and violet higher up.
func (s sky) paintTwilight(p picture, seed uint64) {
	p.paint(p.left(), p.right(), horizon-40, horizon, func(d spot) canvas.Ink {
		if d.py%4 != 1 {
			return leave
		}
		up := (horizon - d.y) / 40
		strength := (1 - math.Abs(d.x-s.x)/130) * (1 - 0.6*up) * (1 - s.high)
		if wave1D(d.x*0.05, seed+uint64(d.py)) > strength*0.75 {
			return leave
		}
		if up < 0.45 {
			return canvas.InkSunOrange
		}
		return canvas.InkSunViolet
	})
}
