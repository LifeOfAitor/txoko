package car

import (
	"math"

	"github.com/LifeOfAitor/txoko/internal/canvas"
	"github.com/LifeOfAitor/txoko/internal/scene"
	"github.com/LifeOfAitor/txoko/internal/scene/nature"
)

// tree is one of the two grown trees by the road. They're the bonsai's, in
// letters, so they stand out against the dots of the landscape.
type tree struct {
	footX, footY float64 // where it stands on the sheet
	wide, tall   float64 // the room it has to grow, in sheet units
	seed         uint64
}

func treesFor(seed uint64) []tree {
	return []tree{
		{footX: 16, footY: 109, wide: 96, tall: 84, seed: seed},
		{footX: 174, footY: 93, wide: 68, tall: 60, seed: seed + 1},
	}
}

// letter is a character placed on the canvas, over the dots.
type letter struct {
	x, y int
	cell canvas.Cell
}

// draw grows the tree on a canvas of its own and returns it in place,
// along with the leaves that can fall from it.
func (t tree) draw(p picture, season scene.Season) (letters []letter, leaves []nature.Mark) {
	cols := int(t.wide * p.scale / canvas.DotsPerCol)
	rows := int(t.tall * p.scale / canvas.DotsPerRow)
	c := canvas.New(cols, rows)
	grown := nature.Grow(t.seed, cols, rows)
	visible, hanging := nature.Reveal(c, grown, 1, season, 0)
	if season == scene.Winter {
		nature.SnowOnBranches(c, grown, visible, 0)
	}
	dx := p.px(t.footX)/canvas.DotsPerCol - grown.BaseX
	dy := p.py(t.footY)/canvas.DotsPerRow - grown.BaseY
	for y := range rows {
		for x, cell := range c.Row(y) {
			if !c.IsEmpty(x, y) {
				letters = append(letters, letter{x + dx, y + dy, cell})
			}
		}
	}
	for _, m := range hanging {
		m.X, m.Y = m.X+dx, m.Y+dy
		leaves = append(leaves, m)
	}
	return letters, leaves
}

// scatter leaves a few flowers on the grass in spring and summer, and
// fallen leaves in autumn.
func scatter(p picture, seed uint64, season scene.Season) (letters []letter) {
	var glyph rune
	var inks []canvas.Ink
	switch season {
	case scene.Spring:
		glyph, inks = '✿', []canvas.Ink{canvas.InkBlossom, canvas.InkBlossomLight}
	case scene.Summer:
		glyph, inks = '✿', []canvas.Ink{canvas.InkPetalYellow}
	case scene.Autumn:
		glyph, inks = ',', []canvas.Ink{canvas.InkAutumnRed, canvas.InkAutumnOrange}
	default:
		return nil
	}
	for y := p.dots.Height()/canvas.DotsPerRow - 1; y >= 0 && p.y(y*canvas.DotsPerRow) > horizon+14; y-- {
		for x := range p.dots.Width() / canvas.DotsPerCol {
			sx, sy := p.x(x*canvas.DotsPerCol), p.y(y*canvas.DotsPerRow+2)
			behindCar := math.Abs(sx-carX) < carHalf+3 && sy < carY
			if nature.Noise(x, y, seed+5) < 0.03 && isLand(sx, sy) && !behindCar {
				letters = append(letters, letter{x, y, canvas.Cell{Rune: glyph, Ink: inks[(x+y)%len(inks)]}})
			}
		}
	}
	return letters
}
