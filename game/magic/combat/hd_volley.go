package combat

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// Use the combat model's actual projectile coordinates, explosion frames
// and target scatter. Only the layer that paints the shot changes.
type volleyStyle struct {
	kind units.Damage
	tint color.NRGBA
}

func (combat *CombatScreen) prepareVolley(u *ArmyUnit, frames []*ebiten.Image) {
	if combat.volleyFrames == nil {
		combat.volleyFrames = make(map[*ebiten.Image]volleyStyle)
	}
	combat.shooter = u
	combat.releaseAt = combat.Counter
	style := styleForVolley(u)
	for _, f := range frames {
		combat.volleyFrames[f] = style
	}
}

func styleForVolley(u *ArmyUnit) volleyStyle {
	style := volleyStyle{kind: u.Unit.GetRangedAttackDamageType(), tint: color.NRGBA{255, 203, 105, 255}}
	if style.kind == units.DamageRangedMagical {
		switch u.GetRangedMagicRealm() {
		case data.NatureMagic:
			style.tint = color.NRGBA{107, 255, 206, 255}
		case data.ChaosMagic:
			style.tint = color.NRGBA{255, 105, 47, 255}
		case data.SorceryMagic:
			style.tint = color.NRGBA{113, 193, 255, 255}
		case data.DeathMagic:
			style.tint = color.NRGBA{216, 124, 255, 255}
		}
	}
	return style
}

func (combat *CombatScreen) drawVolley(dst *ebiten.Image, p *Projectile, frame *ebiten.Image) bool {
	style, ok := combat.volleyFrames[frame]
	if !ok {
		return false
	}
	return combat.paintVolley(dst, p, style)
}

func (combat *CombatScreen) paintVolley(dst *ebiten.Image, p *Projectile, style volleyStyle) bool {
	cx, cy := p.X*scale.ScaleAmount, p.Y*scale.ScaleAmount
	s := scale.ScaleAmount * combat.CameraScale
	dx, dy := math.Cos(p.Angle), math.Sin(p.Angle)
	point := func(along, across float64) (float32, float32) {
		return float32(cx + s*(dx*along-dy*across)), float32(cy + s*(dy*along+dx*across))
	}
	stroke := func(u, v, w, z, width float64, c color.NRGBA) {
		x0, y0 := point(u, v)
		x1, y1 := point(w, z)
		vector.StrokeLine(dst, x0, y0, x1, y1, float32(width*s), c, true)
	}
	disk := func(u, v, r float64, c color.NRGBA) {
		x, y := point(u, v)
		vector.FillCircle(dst, x, y, float32(s*r), c, true)
	}
	c := style.tint
	light := color.NRGBA{255, 251, 232, 255}
	if p.Exploding {
		phase := float64(combat.Counter) * .073
		c.A = 51
		disk(0, 0, 4, c)
		c.A = 223
		for i := range 8 {
			theta := phase + float64(i)*math.Pi*.25
			sx, sy := math.Cos(theta), math.Sin(theta)
			r := 2.4 + float64(i%3)
			stroke(.8*sx, .8*sy, r*sx, r*sy, .32, c)
		}
		disk(0, 0, 1, light)
		return true
	}
	switch style.kind {
	case units.DamageRangedPhysical:
		stroke(-6, 0, .68, 0, .64, color.NRGBA{44, 24, 16, 255})
		stroke(-5, -.11, 0, -.11, .24, c)
		for _, side := range []float64{-1, 1} {
			stroke(-5, 0, -6, .53*side, .35, light)
			stroke(-.27, .48*side, 1, 0, .39, light)
		}
	case units.DamageRangedBoulder:
		disk(0, 0, 1.74, color.NRGBA{55, 42, 37, 255})
		disk(.18, .08, 1.42, color.NRGBA{162, 136, 112, 255})
		disk(.46, .44, .72, color.NRGBA{201, 182, 147, 255})
	default:
		t := float64(combat.Counter)*.52 + p.Angle
		c.A = 49
		stroke(-5, 0, 0, 0, 1.9, c)
		for i := range 5 {
			c.A = uint8(189 - 31*i)
			disk(-1.5*float64(i+1), .67*math.Sin(t+float64(i)*1.62), .41, c)
			c.A = uint8(55 - i*10)
			disk(0, 0, 1.13+float64(i)*.45, c)
		}
		disk(0, 0, 1.04, style.tint)
		disk(0, 0, .722, light)
		stroke(-2, 0, .75, 0, .27, light)
	}
	return true
}
