package car

import (
	"math"

	"github.com/LifeOfAitor/txoko/internal/canvas"
	"github.com/LifeOfAitor/txoko/internal/scene"
	"github.com/LifeOfAitor/txoko/internal/scene/nature"
)

// wave1D is smooth noise along a line: random heights at whole numbers,
// blended in between. It's what gives the mountains their shape.
func wave1D(x float64, salt uint64) float64 {
	i := math.Floor(x)
	f := x - i
	f = f * f * (3 - 2*f)
	return nature.Noise(int(i), 0, salt)*(1-f) + nature.Noise(int(i)+1, 0, salt)*f
}

// fujiX is where mount Fuji rises, over the far ridge.
const fujiX = 116.0

// paintMountains draws two ridges, the near one denser, and mount Fuji with
// its white cap behind them. The side facing
// the sun or the moon is lighter, and winter covers the tops with snow.
func paintMountains(p picture, seed uint64, s sky, season scene.Season) {
	for i, r := range []struct {
		base, peaks, pace float64
		ink               canvas.Ink
		tone              float64
	}{
		{19, 10, 0.035, canvas.InkRockDim, 0.16},
		{11, 12, 0.055, canvas.InkRock, 0.14},
	} {
		salt := seed + uint64(i)*9
		fuji := func(x float64) float64 { // only on the far ridge
			if i > 0 {
				return sheetH
			}
			return horizon - min(38, 44*math.Exp(-math.Abs(x-fujiX)/26))
		}
		top := func(x float64) float64 { // lower on both sides, where the sun rises and sets
			rise := 0.4 + 0.6*min(1, max(0, min(x/90, (190-x)/50)))
			ridge := horizon - rise*(r.base+r.peaks*(wave1D(x*r.pace, salt)-0.35)) - 3*wave1D(x*0.22, salt+1)
			return min(ridge, fuji(x))
		}
		p.paint(p.left(), p.right(), p.top(), horizon, func(d spot) canvas.Ink {
			t := top(d.x)
			ink := r.ink
			jagged := 5 * wave1D(d.x*0.3, salt+2)
			capped := t == fuji(d.x) && d.y < horizon-27+jagged
			if capped || season == scene.Winter && d.y < t+9+jagged {
				ink = canvas.InkSnow
			}
			switch {
			case d.y < t:
				return leave
			case d.y < t+p.line(1.2):
				return ink
			}
			tone := r.tone * 0.5
			if capped {
				tone = 0.4
			}
			if climbs := top(d.x+2) < top(d.x-2); climbs == (s.x < d.x) {
				tone = r.tone * 1.7
			}
			return d.shade(tone*(1-(d.y-t)/60), ink)
		})
	}
}

// coast and shore bound the sea: its right side, along the road, and its
// near side.
func coast(y float64) float64 { return roadMiddle(y) - roadHalf(y) - 5 - (y-horizon)*0.9 }
func shore(x float64) float64 { return 84 + 3*math.Sin(x*0.06) + 2*math.Sin(x*0.17) }

func isSea(x, y float64) bool { return y >= horizon && x <= coast(y) && y <= shore(x) }

// paintSea draws waves that get longer and farther apart as they come
// closer, and the glitter below the sun or the moon.
func paintSea(p picture, seed uint64, s sky, drift int) {
	water, glitter := canvas.InkWater, s.sunInk(s.y)
	if s.night {
		water, glitter = canvas.InkWaterDim, canvas.InkMoon
	}
	p.paint(p.left(), coast(horizon), horizon, 90, func(d spot) canvas.Ink {
		if !isSea(d.x, d.y) {
			return leave
		}
		if d.x > coast(d.y)-p.line(1) || d.y > shore(d.x)-p.line(1) {
			return d.shade(0.6, canvas.InkCloud) // foam along the beach
		}
		near := d.y - horizon
		if s.x < 115 && d.py%2 == 0 {
			shine := 1 - math.Abs(d.x-s.x)/(4+near*0.55)
			if nature.Noise(d.px/3, d.py+drift*57, seed) < shine*0.75 {
				return glitter
			}
		}
		crest := math.Sin((d.y + 1.3*math.Sin(d.x*0.09+d.y+float64(drift)*0.5)) / (1.5 + near*0.16) * 2.2)
		if crest > 0.72 && nature.Noise(int(d.x/(3+near*0.2)), int(d.y)*7, seed) > 0.45 {
			return water
		}
		return canvas.InkNone
	})
}

// ground is the color of what covers the land.
func ground(season scene.Season) canvas.Ink {
	switch season {
	case scene.Winter:
		return canvas.InkSnow
	case scene.Autumn:
		return canvas.InkAutumnGold
	}
	return canvas.InkGrass
}

func isLand(x, y float64) bool {
	return y > horizon && !isSea(x, y) && math.Abs(x-roadMiddle(y)) > roadHalf(y)
}

// paintLand only hints at what covers the ground, like the waves do with
// the sea: scattered tufts of grass, or short drifts of snow in winter.
// They get bigger and farther apart as they come closer.
func paintLand(p picture, seed uint64, season scene.Season) {
	ink := ground(season)
	for y := horizon + 5; y < sheetH; y += 3 + 5*closeness(y) {
		size := 0.6 + 1.2*closeness(y)
		for x := p.left(); x < p.right(); x += 11 * size {
			n := func(salt uint64) float64 { return nature.Noise(int(math.Floor(x*4)), int(y*4), seed+salt) }
			if n(20) > 0.42 {
				continue
			}
			footX, footY := x+n(21)*9*size, y+n(22)*2
			if !isLand(footX, footY) {
				continue
			}
			if season == scene.Winter {
				p.paint(footX, footX+(4+8*n(23))*size, footY, footY, func(d spot) canvas.Ink {
					if isLand(d.x, d.y) {
						return ink
					}
					return leave
				})
				continue
			}
			for blade, tall := range []float64{1.2, 2.6, 1.8} {
				bx := footX + float64(blade-1)*1.6*size
				p.paint(bx, bx, footY-tall*size, footY, func(spot) canvas.Ink { return ink })
			}
		}
	}
}

// hill is the top of the headland the village stands on.
func hill(x float64) float64 {
	u := (x - 52) / 34
	return horizon + 2 - 7*max(0, 1-u*u)
}

// paintVillage draws a headland across the water with a few houses, a
// pagoda and, standing in the sea, a torii. Its windows light up with the
// street lamps.
func paintVillage(p picture, s sky, season scene.Season) {
	grass := ground(season)
	p.paint(18, 88, hill(52), horizon+3, func(d spot) canvas.Ink {
		switch top := hill(d.x); {
		case d.y < top:
			return leave
		case d.y < top+p.line(1.2):
			return grass
		}
		return d.shade(0.12, grass)
	})

	wall, roof := canvas.InkPot, canvas.InkRoof
	if season == scene.Winter {
		roof = canvas.InkSnow
	}
	if s.night {
		wall = canvas.InkRock
	}
	for i, x := range []float64{28, 36, 44, 63, 71} {
		foot := hill(x+3) + 3
		paintHouse(p, x, foot, 4+float64(i%2), wall, roof)
		if s.lamps {
			p.lightCell(x+3, foot-2)
		}
	}
	paintPagoda(p, 56, hill(56)+2, wall, roof)
	if s.lamps {
		p.lightCell(56, hill(56)-1)
	}
	paintTorii(p, 82, 72)
}

// paintHouse draws a small house tall units high with a pitched roof.
func paintHouse(p picture, x, foot, tall float64, wall, roof canvas.Ink) {
	const wide = 6.0
	eaves := foot - tall
	p.paint(x-2, x+wide+2, eaves-4, foot, func(d spot) canvas.Ink {
		in, up := d.x-x, eaves-d.y // into the house, above the eaves
		switch {
		case up > 0 && up < 4 && in > up-1 && in < wide+1-up:
			return roof
		case up > 0 || in < 0 || in >= wide || d.y >= foot:
			return leave
		case in < p.line(1) || in >= wide-p.line(1) || d.y >= foot-p.line(1):
			return wall
		}
		return canvas.InkNone
	})
}

// paintPagoda draws three floors, each with its own roof and smaller than
// the one below, and a spire.
func paintPagoda(p picture, x, foot float64, wall, roof canvas.Ink) {
	const floor, floors = 5.0, 3.0
	p.paint(x-7, x+7, foot-floor*floors-4, foot, func(d spot) canvas.Ink {
		up, side := foot-d.y, math.Abs(d.x-x)
		level := math.Floor(up / floor)
		half := 3.4 - 0.7*level
		switch within := up - level*floor; {
		case up < 0:
			return leave
		case level >= floors: // the spire
			if side < p.line(0.8)/2 {
				return roof
			}
		case within >= 3 && side < half+3-(within-3):
			return roof
		case within < 3 && side < half:
			return wall
		}
		return leave
	})
}

// paintTorii draws a red gate standing in the water.
func paintTorii(p picture, x, foot float64) {
	p.paint(x-9, x+9, foot-14, foot, func(d spot) canvas.Ink {
		up, side := foot-d.y, math.Abs(d.x-x)
		switch {
		case up > 12 && side < 8.5, up > 8.3 && up < 9.7 && side < 6.5, up <= 12 && math.Abs(side-5) < p.line(1.4)/2:
			return canvas.InkRoof
		}
		return leave
	})
}

// lightCell turns the whole cell at (x, y) into a small lit window. A cell
// has a single color, so anything else in it would win or tint it.
func (p picture) lightCell(x, y float64) {
	px := p.px(x) / canvas.DotsPerCol * canvas.DotsPerCol
	py := p.py(y) / canvas.DotsPerRow * canvas.DotsPerRow
	for dy := range canvas.DotsPerRow {
		for dx := range canvas.DotsPerCol {
			ink := canvas.InkNone
			if dy == 1 || dy == 2 {
				ink = canvas.InkLamp
			}
			p.dots.Set(px+dx, py+dy, ink)
		}
	}
}
