package skin

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

func medals(rank int) (tier, count int) {
	if rank <= 0 {
		return 0, 0
	}
	return min(2, (rank-1)/3), 1 + (rank-1)%3
}

// DrawRank uses framebuffer coordinates so the wide sidebar and scaled
// panels can share the same beaded rim. Recruit and base hero have none.
func DrawRank(dst *ebiten.Image, x, y, diameter, rank int, alpha float32) {
	tier, count := medals(rank)
	shade := [3]color.NRGBA{{112, 140, 163, 255}, {190, 106, 15, 255}, {148, 18, 41, 255}}[tier]
	face := [3]color.NRGBA{{222, 239, 245, 255}, {255, 201, 58, 255}, {255, 77, 63, 255}}[tier]
	r := float32(diameter) * .5
	for i := range count {
		cx, cy := float32(x+i*(diameter+2))+r, float32(y)+r
		circle := func(dx, dy, size float32, c color.NRGBA) {
			vector.FillCircle(dst, cx+r*dx, cy+r*dy, r*size, fade(c, alpha), true)
		}
		circle(0, .07, 1.05, color.NRGBA{14, 9, 10, 232})
		circle(0, 0, .87, shade)
		circle(0, -.08, .75, face)
		circle(0, .025, .50, shade)
		circle(.01, .11, .38, face)
		circle(-.35, -.54, .19, Cream)
	}
}

// SpellGems is a count as well as a color. Each faceted stone has a dark
// keyline for the parchment, including during a moving page turn.
func SpellGems(dst *ebiten.Image, box image.Rectangle, tier int, alpha float32) {
	if tier < 1 || tier > 4 {
		return
	}
	hue := [4]color.NRGBA{{60, 128, 104, 255}, {42, 118, 184, 255}, {143, 71, 169, 255}, {215, 113, 18, 255}}[tier-1]
	r := scale.ScaleRect(box)
	size := min(float32(r.Dx())/4, float32(r.Dy())*.82)
	x := float32(r.Min.X+r.Max.X)/2 - size*float32(tier-1)/2
	y := float32(r.Min.Y+r.Max.Y) / 2
	for i := 0; i < tier; i++ {
		cx := x + size*float32(i)
		facet := func(w, h float32, c color.NRGBA) {
			var p vector.Path
			p.MoveTo(cx, y-size*h)
			p.LineTo(cx+size*w, y)
			p.LineTo(cx, y+size*h)
			p.LineTo(cx-size*w, y)
			p.Close()
			op := vector.DrawPathOptions{AntiAlias: true}
			op.ColorScale.ScaleWithColor(fade(c, alpha))
			vector.FillPath(dst, &p, nil, &op)
		}
		facet(.48, .60, Ink)
		facet(.34, .45, hue)
		vector.StrokeLine(dst, cx-.19*size, y, cx, y-.27*size, .11*size, fade(Cream, alpha), true)
	}
}
