// Package car draws a road by the sea, seen from behind a blue car. The
// landscape stays still and calm: only the center line, the car and the
// water move a little. Growth is the time of day: the sun crosses the sky
// in its first half and the moon in the second, when the street lamps and
// the windows of the village across the water light up.
//
// The landscape is drawn with braille dots, eight per cell, and the trees
// with letters, like the bonsai.
package car

import (
	"math"
	"sync"

	"github.com/LifeOfAitor/txoko/internal/canvas"
	"github.com/LifeOfAitor/txoko/internal/scene"
	"github.com/LifeOfAitor/txoko/internal/scene/nature"
)

// Scene exposes the road through the scene.Scene interface.
type Scene struct{}

// Name implements scene.Scene.
func (Scene) Name() string { return "car" }

// Night implements scene.Daylight: here growth, not the clock, decides.
func (Scene) Night(growth float64) bool { return isNight(nature.Clamp01(growth)) }

// Draw implements scene.Scene.
func (Scene) Draw(c *canvas.Canvas, seed uint64, s scene.State) { Draw(c, seed, s) }

// Draw paints the road onto c, replacing whatever was there.
func Draw(c *canvas.Canvas, seed uint64, s scene.State) {
	c.Clear()
	if c.Width() < 12 || c.Height() < 6 {
		return
	}
	l := landscapeFor(c.Width(), c.Height(), seed, s)

	p := l.picture
	p.dots = p.dots.Clone()
	paintCenterLine(p, s.Frame)
	paintCar(p, l.sky, s.Frame)
	p.dots.Draw(c)
	for _, t := range l.letters {
		c.Set(t.x, t.y, t.cell.Rune, t.cell.Ink)
	}

	if l.sky.night {
		dim(c, p)
		nature.DrawFireflies(c, c.Height()-2, l.leaves, 1, s.Frame, s.Season)
	}
	nature.DrawWeather(c, seed, c.Height()-1, l.leaves, 1, s.Frame, s.Season)
}

// dim puts the night's shadow over everything that has no light of its own
// and isn't lit by the street lamp. Leaves right under it turn warm.
func dim(c *canvas.Canvas, p picture) {
	for y := range c.Height() {
		for x, cell := range c.Row(y) {
			switch cell.Ink {
			case canvas.InkMoon, canvas.InkMoonDark, canvas.InkStar, canvas.InkStarDim, canvas.InkLamp, canvas.InkTailLight:
				continue
			}
			light := litByLamp(p.x(x*canvas.DotsPerCol), p.y(y*canvas.DotsPerRow))
			switch isLeaf := cell.Rune < 0x2800 && cell.Ink != canvas.InkWood && cell.Ink != canvas.InkWoodDim; {
			case light == 0:
				c.Shade(x, y)
			case light > 0.25 && isLeaf && cell.Rune != ' ':
				c.Set(x, y, cell.Rune, canvas.InkLamp)
			}
		}
	}
}

// landscape is everything that stays still.
type landscape struct {
	picture picture
	sky     sky
	letters []letter
	leaves  []nature.Mark
}

// Growth moves the sun in small steps, and the clouds and the waves drift
// slowly, so the same landscape serves many frames.
const (
	skySteps   = 500 // positions of the sun and the moon
	driftEvery = 30  // frames between steps of the clouds and the waves
)

type landscapeKey struct {
	w, h, step, drift int
	seed              uint64
	season            scene.Season
	phase             float64
}

// Painting a landscape costs far more than adding the moving parts, so the
// last one is kept.
var cache struct {
	sync.Mutex
	key  landscapeKey
	last *landscape
}

func landscapeFor(w, h int, seed uint64, s scene.State) *landscape {
	key := landscapeKey{
		w: w, h: h, seed: seed, season: s.Season, phase: s.MoonPhase,
		step: int(math.Floor(nature.Clamp01(s.Growth) * skySteps)), drift: s.Frame / driftEvery,
	}
	cache.Lock()
	defer cache.Unlock()
	if cache.last == nil || cache.key != key {
		cache.key, cache.last = key, newLandscape(key)
	}
	return cache.last
}

// newLandscape paints from the back to the front, so what's closer covers
// what's behind it.
func newLandscape(k landscapeKey) *landscape {
	p := newPicture(k.w, k.h)
	l := &landscape{picture: p, sky: newSky(p, float64(k.step)/skySteps, k.phase)}
	trees := treesFor(k.seed)

	l.sky.paint(p, k.seed, k.drift)
	paintMountains(p, k.seed, l.sky, k.season)
	paintSea(p, k.seed, l.sky, k.drift)
	paintVillage(p, l.sky, k.season)
	paintLand(p, k.seed, k.season)
	paintAsphalt(p, k.seed)
	if !l.sky.night {
		for _, t := range trees {
			paintTreeShadow(p, l.sky, t)
		}
	}
	paintRoadEdges(p)
	paintGuardrail(p)
	paintLamps(p, l.sky)

	l.letters = scatter(p, k.seed, k.season)
	for _, t := range trees {
		letters, leaves := t.draw(p, k.season)
		l.letters = append(l.letters, letters...)
		l.leaves = append(l.leaves, leaves...)
	}
	return l
}
