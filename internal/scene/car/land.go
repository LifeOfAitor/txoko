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

// paintMountains draws two ridges, the near one denser. The side facing
// the sun or the moon is lighter, and winter covers the tops with snow.
func paintMountains(p picture, seed uint64, s sky, season scene.Season) {
	for i, r := range []struct {
		base, peaks, pace float64
		ink               canvas.Ink
		tone              float64
	}{
		{21, 15, 0.035, canvas.InkRockDim, 0.16},
		{11, 12, 0.055, canvas.InkRock, 0.14},
	} {
		salt := seed + uint64(i)*9
		top := func(x float64) float64 { // lower on the left, over the sea
			rise := 0.45 + 0.55*min(1, max(0, x/90))
			return horizon - r.base*rise - r.peaks*(wave1D(x*r.pace, salt)-0.35) - 3*wave1D(x*0.22, salt+1)
		}
		p.paint(p.left(), p.right(), p.top(), horizon, func(d spot) canvas.Ink {
			t := top(d.x)
			ink := r.ink
			if season == scene.Winter && d.y < t+9+5*wave1D(d.x*0.3, salt+2) {
				ink = canvas.InkSnow
			}
			switch {
			case d.y < t:
				return leave
			case d.y < t+p.line(1.2):
				return ink
			}
			tone := r.tone * 0.5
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
	water, glitter := canvas.InkWater, canvas.InkSun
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

// ground is the color and the thickness of what covers the land.
func ground(season scene.Season) (ink canvas.Ink, tone float64) {
	switch season {
	case scene.Winter:
		return canvas.InkSnow, 0.22
	case scene.Autumn:
		return canvas.InkAutumnGold, 0.06
	}
	return canvas.InkGrass, 0.06
}

func isLand(x, y float64) bool {
	return y > horizon && !isSea(x, y) && math.Abs(x-roadMiddle(y)) > roadHalf(y)
}

func paintLand(p picture, seed uint64, season scene.Season) {
	ink, tone := ground(season)
	p.paint(p.left(), p.right(), horizon, sheetH, func(d spot) canvas.Ink {
		if !isLand(d.x, d.y) {
			return leave
		}
		return d.shade(tone+0.10*wave1D(d.x*0.08+d.y*0.13, seed), ink)
	})
}

// hill is the top of the headland the village stands on.
func hill(x float64) float64 {
	u := (x - 52) / 34
	return horizon + 2 - 7*max(0, 1-u*u)
}

// paintVillage draws a headland across the water with a few houses and a
// church. Its windows light up with the street lamps.
func paintVillage(p picture, s sky, season scene.Season) {
	grass, _ := ground(season)
	p.paint(18, 88, hill(52), horizon+3, func(d spot) canvas.Ink {
		switch top := hill(d.x); {
		case d.y < top:
			return leave
		case d.y < top+p.line(1.2):
			return grass
		}
		return d.shade(0.35, grass)
	})

	wall, roof := canvas.InkPot, canvas.InkRoof
	if season == scene.Winter {
		roof = canvas.InkSnow
	}
	if s.night {
		wall = canvas.InkRock
	}
	for i, x := range []float64{30, 38, 46, 55, 62, 71} {
		wide, tall := 6.0, 4.0+float64(i%2)
		if i == 3 {
			wide, tall = 4, 9 // the church
		}
		foot := hill(x+wide/2) + 3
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
		if s.lamps {
			p.lightCell(x+wide/2, eaves+tall/2)
		}
	}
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
