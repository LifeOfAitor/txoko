package car

import (
	"math"

	"github.com/LifeOfAitor/txoko/internal/canvas"
)

// The car, seen from behind. It's drawn around its middle, with v going up
// from the ground.
const (
	carX     = 124.0
	carY     = 112.0
	carHalf  = 19.0
	carTall  = 33.0
	roofline = 20.0 // where the body ends and the cabin starts
)

// sway is how many dots the car drifts sideways: now and then a single
// column to either side, as if following the road.
func sway(frame int) int {
	return canvas.DotsPerCol * int(math.Round(0.8*math.Sin(float64(frame)*0.04)))
}

func paintCar(p picture, s sky, frame int) {
	// The middle sits between two columns, so both sides come out alike.
	mid := p.px(carX)/canvas.DotsPerCol*canvas.DotsPerCol + sway(frame)
	ground := p.py(carY)
	reach := int(math.Ceil((carHalf + 1) * p.scale))

	for py := ground - int(carTall*p.scale); py < ground+int(6*p.scale); py++ {
		for px := mid - reach; px < mid+reach; px++ {
			side := math.Abs(float64(px-mid)+0.5) / p.scale
			up := (float64(ground-py) - 0.5) / p.scale
			ink := carInk(side, up)
			if up < 0 {
				ink = underCar(spot{px: max(px, 0), py: py}, s, side, -up)
			}
			if ink != leave {
				p.dots.Set(px, py, ink)
			}
		}
	}
	for _, x := range []float64{8, 14} {
		paintTailLight(p, mid, x)
		paintTailLight(p, mid, -x)
	}
}

// carInk is the car's color up units above the ground and side units away
// from its middle. Both sides are the same.
func carInk(side, up float64) canvas.Ink {
	body := carHalf
	if up < 6 || up > roofline-2 {
		body-- // rounded corners
	}
	switch {
	case up < 4: // the wheels
		if side > 12 && side < 18 {
			return canvas.InkRock
		}
		if side < 12 {
			return canvas.InkNone
		}
		return leave
	case up < roofline:
		switch {
		case side > body:
			return leave
		case up < 8 && side < 6: // the license plate
			if up > 5 && up < 7 && side < 5 {
				return canvas.InkPot
			}
			return canvas.InkNone
		case up > 8 && up < 9 && side < 17, up > 16 && up < 17 && side < 12:
			return canvas.InkNone // the gaps between panels
		}
		return canvas.InkCar
	case up > 23 && up < 25 && side < carHalf: // the wing
		return canvas.InkCarDim
	case up < 23 && side > 12 && side < 15: // and its supports
		return canvas.InkCarDim
	}
	cabin := 17 - 6*(up-roofline)/(carTall-roofline) // narrower towards the roof
	switch {
	case side > cabin:
		return leave
	case up > carTall-2 || side > cabin-2.2:
		return canvas.InkCar
	}
	return canvas.InkNone // the rear window
}

// underCar is the road below the car: its shadow by day, the glow of its
// lights by night.
func underCar(d spot, s sky, side, down float64) canvas.Ink {
	tone, ink := 0.6, canvas.InkRockDim
	if s.night {
		tone, ink = 0.45*(1-down/6), canvas.InkTailLight
	}
	if side > carHalf-1 || !s.night && down > 2 || d.shade(tone, ink) == canvas.InkNone {
		return leave
	}
	return ink
}

// paintTailLight draws a round light x units from the middle. It's lined
// up with the cells, because a cell that mixed red and blue would have to
// choose one.
func paintTailLight(p picture, mid int, x float64) {
	cx := mid + int(math.Round(x*p.scale/canvas.DotsPerCol))*canvas.DotsPerCol
	cy := p.py(carY-14.5)/canvas.DotsPerRow*canvas.DotsPerRow + canvas.DotsPerRow/2
	r := max(1, int(math.Round(2*p.scale)))
	for dy := -2; dy < 2; dy++ {
		for dx := -r; dx < r; dx++ {
			corner := (dx == -r || dx == r-1) && (dy == -2 || dy == 1)
			ink := canvas.InkTailLight
			if corner {
				ink = canvas.InkNone
			}
			p.dots.Set(cx+dx, cy+dy, ink)
		}
	}
}
