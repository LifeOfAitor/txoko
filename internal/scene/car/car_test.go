package car

import (
	"math"
	"testing"

	"github.com/LifeOfAitor/txoko/internal/canvas"
	"github.com/LifeOfAitor/txoko/internal/scene"
	"github.com/LifeOfAitor/txoko/internal/testutil/golden"
)

const testSeed = 7

const (
	noon     = 0.25
	dusk     = 0.47
	midnight = 0.75
)

func render(w, h int, s scene.State) *canvas.Canvas {
	c := canvas.New(w, h)
	Scene{}.Draw(c, testSeed, s)
	return c
}

// count is how many cells of a canvas have one of the given inks.
func count(c *canvas.Canvas, inks ...canvas.Ink) int {
	n := 0
	for y := range c.Height() {
		for _, cell := range c.Row(y) {
			for _, ink := range inks {
				if cell.Ink == ink {
					n++
				}
			}
		}
	}
	return n
}

func TestGolden(t *testing.T) {
	for _, tt := range []struct {
		name string
		w, h int
		s    scene.State
	}{
		{"noon", 96, 30, scene.State{Growth: noon}},
		{"dusk", 96, 30, scene.State{Growth: dusk, Season: scene.Autumn}},
		{"midnight", 96, 30, scene.State{Growth: midnight, MoonPhase: 0.3}},
		{"winter", 96, 30, scene.State{Growth: midnight, MoonPhase: 0.7, Season: scene.Winter, Frame: 40}},
		{"narrow", 34, 24, scene.State{Growth: noon, Season: scene.Spring}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			golden.Assert(t, tt.name, render(tt.w, tt.h, tt.s).String())
		})
	}
}

func TestScene(t *testing.T) {
	if name := (Scene{}).Name(); name != "car" {
		t.Errorf("Name() = %q", name)
	}
	var d scene.Daylight = Scene{}
	if d.Night(0) || d.Night(noon) || !d.Night(midnight) || !d.Night(1) || !d.Night(3) {
		t.Error("the first half of the growth is a day, the second a night")
	}
}

// TestSunAndMoonShowTheProgress: both cross the sky from left to right as
// the scene grows, and they're in view at any pane size.
func TestSunAndMoonShowTheProgress(t *testing.T) {
	p := newPicture(96, 30)
	for _, half := range []float64{0, 0.5} {
		prev := math.Inf(-1)
		for g := half; g < half+0.5; g += 0.02 {
			s := newSky(p, g, 0.5)
			if s.night != (half > 0) || s.x <= prev {
				t.Fatalf("at %.2f: night %v, x %.1f after %.1f", g, s.night, s.x, prev)
			}
			prev = s.x
		}
	}
	for _, size := range [][2]int{{96, 30}, {34, 14}, {32, 50}, {180, 20}, {200, 55}} {
		for _, g := range []float64{0.04, 0.15, noon, 0.35, 0.45} {
			if count(render(size[0], size[1], scene.State{Growth: g}), canvas.InkSun, canvas.InkSunGold, canvas.InkSunOrange) < 2 {
				t.Errorf("%v at %.2f: no sun", size, g)
			}
		}
		for _, g := range []float64{0.6, midnight, 0.9, 1} {
			if count(render(size[0], size[1], scene.State{Growth: g, MoonPhase: 0.3}), canvas.InkMoon) < 2 {
				t.Errorf("%v at %.2f: no moon", size, g)
			}
		}
	}
}

// TestTallSky: in a tall canvas the sun climbs to the upper half of the
// sky at noon instead of staying close to the mountains, and never leaves it.
func TestTallSky(t *testing.T) {
	for _, size := range [][2]int{{55, 50}, {32, 60}, {82, 60}} {
		p := newPicture(size[0], size[1])
		noonSky := newSky(p, noon, 0)
		if middle := (p.top() + horizon) / 2; noonSky.y > middle {
			t.Errorf("%v: at noon the sun is at %.0f, below the middle of the sky (%.0f)", size, noonSky.y, middle)
		}
		for g := 0.0; g <= 1; g += 0.01 {
			if s := newSky(p, g, 0); s.y-discRadius < p.top() {
				t.Fatalf("%v at %.2f: the sun or the moon leaves the canvas", size, g)
			}
		}
	}
}

// TestMoonPhase: the moon follows the phase it's given.
func TestMoonPhase(t *testing.T) {
	lit := func(phase float64) int {
		return count(render(96, 30, scene.State{Growth: midnight, MoonPhase: phase}), canvas.InkMoon)
	}
	if thin, full := lit(0.15), lit(0.5); thin == 0 || full <= thin {
		t.Errorf("a thin moon has %d cells lit and a full one %d", thin, full)
	}
}

// TestSunColors: the sun is orange and violet when it rises and sets,
// golden in between, and only then yellow.
func TestSunColors(t *testing.T) {
	has := func(g float64, ink canvas.Ink) bool { return count(render(96, 30, scene.State{Growth: g}), ink) > 0 }
	for _, g := range []float64{0.03, dusk} {
		if !has(g, canvas.InkSunOrange) || !has(g, canvas.InkSunViolet) || has(g, canvas.InkSun) {
			t.Errorf("at %.2f the sky should be orange and violet", g)
		}
	}
	if !has(0.16, canvas.InkSunGold) || has(0.16, canvas.InkSunViolet) {
		t.Error("the morning sun is golden")
	}
	if !has(noon, canvas.InkSun) || has(noon, canvas.InkSunGold) || has(noon, canvas.InkSunOrange) {
		t.Error("the noon sun is yellow")
	}
}

// TestNightIsEven: at night the lamps light the ground and the leaves near
// them, not a patch of the landscape behind.
func TestNightIsEven(t *testing.T) {
	c := render(96, 30, scene.State{Growth: midnight, MoonPhase: 0.3})
	for y := range c.Height() {
		for x, cell := range c.Row(y) {
			switch cell.Ink {
			case canvas.InkRock, canvas.InkRockDim, canvas.InkWaterDim, canvas.InkGrass:
				if !cell.Shadow {
					t.Fatalf("%q at (%d, %d) is out of the shadow", cell.Rune, x, y)
				}
			}
		}
	}
}

// TestDrivesOnTheLeft, as in Japan: the whole car fits in its lane.
func TestDrivesOnTheLeft(t *testing.T) {
	middle, half := roadMiddle(carY), roadHalf(carY)
	if carX-carHalf < middle-half || carX+carHalf > middle {
		t.Errorf("the car goes from %v to %v and its lane from %v to %v", carX-carHalf, carX+carHalf, middle-half, middle)
	}
}

// TestLampsAndWindows light up at dusk, and never in the middle of the day.
func TestLampsAndWindows(t *testing.T) {
	lit := func(g float64) int { return count(render(96, 30, scene.State{Growth: g}), canvas.InkLamp) }
	if n := lit(noon); n != 0 {
		t.Errorf("%d lit cells at noon", n)
	}
	if lit(dusk) == 0 || lit(midnight) == 0 {
		t.Error("the lamps should be on at dusk and at night")
	}
}

// TestShadows: a tree's shadow points away from the sun, and is longer
// when the sun is low.
func TestShadows(t *testing.T) {
	tr := tree{footX: 96, footY: 100, wide: 60, tall: 60} // in the middle, with room on both sides
	reach := func(s sky) (left, right float64) {
		p := newPicture(96, 30)
		paintTreeShadow(p, s, tr)
		for py := range p.dots.Height() {
			for px := range p.dots.Width() {
				if p.dots.At(px, py) != canvas.InkNone {
					left, right = min(left, p.x(px)-tr.footX), max(right, p.x(px)-tr.footX)
				}
			}
		}
		return left, right
	}
	if left, right := reach(sky{x: 20, high: 0.5}); right <= -left {
		t.Errorf("with the sun on the left the shadow goes right: %v to %v", left, right)
	}
	if left, right := reach(sky{x: 170, high: 0.5}); right >= -left {
		t.Errorf("with the sun on the right the shadow goes left: %v to %v", left, right)
	}
	_, low := reach(sky{x: 20, high: 0.4})
	if _, high := reach(sky{x: 20, high: 0.9}); low <= high {
		t.Errorf("a low sun makes longer shadows: %v, then %v with a higher sun", low, high)
	}
}

func TestSeasons(t *testing.T) {
	at := func(s scene.Season) *canvas.Canvas { return render(96, 30, scene.State{Growth: noon, Season: s}) }
	if c := at(scene.Winter); count(c, canvas.InkSnow) < 2*count(at(scene.Summer), canvas.InkSnow) || count(c, canvas.InkGrass, canvas.InkLeaf) != 0 {
		t.Error("winter covers the land, the roofs and the trees with snow")
	}
	if count(at(scene.Spring), canvas.InkBlossom) == 0 {
		t.Error("the trees blossom in spring")
	}
	if c := at(scene.Autumn); count(c, canvas.InkAutumnRed) == 0 || count(c, canvas.InkGrass) != 0 {
		t.Error("autumn turns the land and the trees red and gold")
	}
	if c := at(scene.Summer); count(c, canvas.InkGrass) == 0 || count(c, canvas.InkLeaf, canvas.InkLeafDark) == 0 {
		t.Error("summer is green")
	}
}

// TestCalm: the scene has to be easy on the eyes. From one frame to the
// next only a small part of it may change.
func TestCalm(t *testing.T) {
	prev := render(96, 30, scene.State{Growth: noon})
	for frame := 1; frame < 200; frame++ {
		cur := render(96, 30, scene.State{Growth: noon, Frame: frame})
		changed := 0
		for y := range cur.Height() {
			for x := range cur.Width() {
				if cur.At(x, y) != prev.At(x, y) {
					changed++
				}
			}
		}
		if limit := 96 * 30 / 10; changed > limit {
			t.Fatalf("frame %d changes %d cells, over %d", frame, changed, limit)
		}
		prev = cur
	}
}

// TestCenterLineMoves, and repeats itself: it's the only sign that we're
// driving.
func TestCenterLineMoves(t *testing.T) {
	line := func(frame int) *picture {
		p := newPicture(96, 30)
		paintCenterLine(p, frame)
		return &p
	}
	dots := func(p *picture) (n int, sum float64) {
		for py := range p.dots.Height() {
			for px := range p.dots.Width() {
				if p.dots.At(px, py) != canvas.InkNone {
					n, sum = n+1, sum+float64(py)
				}
			}
		}
		return n, sum
	}
	n, sum := dots(line(0))
	if _, moved := dots(line(5)); n == 0 || moved == sum {
		t.Error("the dashes should move")
	}
	if _, again := dots(line(40)); math.Abs(again-sum) > sum*0.02 {
		t.Error("after a whole dash the line looks the same again")
	}
}

// TestCar: it has two wheels on the ground, four lights, and it's the same
// on both sides.
func TestCar(t *testing.T) {
	p := newPicture(96, 30)
	paintCar(p, sky{}, 0)
	mid, ground := p.px(carX)/2*2, p.py(carY)
	for py := range p.dots.Height() {
		for dx := range 25 {
			l, r := p.dots.At(mid-1-dx, py), p.dots.At(mid+dx, py)
			if py < ground && l != r {
				t.Fatalf("the car isn't symmetric at height %d, %d dots from the middle", ground-py, dx)
			}
		}
	}
	runs := func(py int, ink canvas.Ink) (n int) {
		for px := 1; px < p.dots.Width(); px++ {
			if p.dots.At(px, py) == ink && p.dots.At(px-1, py) != ink {
				n++
			}
		}
		return n
	}
	if n := runs(ground-2, canvas.InkRock); n != 2 {
		t.Errorf("%d wheels", n)
	}
	if n := runs(p.py(carY-14.5), canvas.InkTailLight); n != 4 {
		t.Errorf("%d tail lights", n)
	}
	for frame := range 400 {
		if s := sway(frame); s%canvas.DotsPerCol != 0 || s < -2 || s > 2 {
			t.Fatalf("frame %d: the car sways %d dots", frame, s)
		}
	}
}

// TestLandAndSea never overlap, and neither covers the road.
func TestLandAndSea(t *testing.T) {
	for y := horizon + 1; y < sheetH; y++ {
		for x := 0.0; x < sheetW; x++ {
			onRoad := math.Abs(x-roadMiddle(y)) <= roadHalf(y)
			if isLand(x, y) && (isSea(x, y) || onRoad) || isSea(x, y) && onRoad {
				t.Fatalf("(%v, %v): land %v, sea %v, road %v", x, y, isLand(x, y), isSea(x, y), onRoad)
			}
		}
	}
}

// TestPlaces: going from the sheet to the grid and back stays on the spot.
func TestPlaces(t *testing.T) {
	for _, size := range [][2]int{{96, 30}, {32, 50}, {200, 55}} {
		p := newPicture(size[0], size[1])
		for px := range p.dots.Width() {
			if got := p.px(p.x(px)); got != px {
				t.Fatalf("%v: column %d goes to %d", size, px, got)
			}
		}
		for py := range p.dots.Height() {
			if got := p.py(p.y(py)); got != py {
				t.Fatalf("%v: row %d goes to %d", size, py, got)
			}
		}
	}
}

// TestKeptLandscape: the landscape that's kept between frames never shows
// up in a picture it wasn't painted for.
func TestKeptLandscape(t *testing.T) {
	day, night := scene.State{Growth: noon, Frame: 9}, scene.State{Growth: midnight, MoonPhase: 0.3}
	first := render(80, 24, day).String()
	if render(80, 24, night).String() == first {
		t.Error("day and night should look different")
	}
	if render(80, 24, day).String() != first {
		t.Error("the same state drew two different pictures")
	}
}

func TestAnySizeIsSafe(_ *testing.T) {
	for w := 0; w < 130; w += 9 {
		for h := 0; h < 60; h += 5 {
			for i, season := range scene.Seasons {
				render(w, h, scene.State{Growth: float64(i) / 3, Season: season, Frame: w * h, MoonPhase: 0.6})
			}
		}
	}
}

func BenchmarkDraw(b *testing.B) {
	c := canvas.New(200, 55)
	for i := range b.N {
		Draw(c, testSeed, scene.State{Growth: midnight, Frame: i, MoonPhase: 0.3})
	}
}

func BenchmarkLandscape(b *testing.B) {
	for i := range b.N {
		newLandscape(landscapeKey{w: 200, h: 55, step: 300, drift: i, seed: testSeed, phase: 0.3})
	}
}
