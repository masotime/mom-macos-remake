package game

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

func sceneEase(start, end, tick float64) float64 {
	t := min(1, max(0, (tick-start)/(end-start)))
	return t * t * (3 - 2*t)
}

// The companion watches from the far end of the desk, facing the book.
func deskFamiliar(dst *ebiten.Image, realm data.MagicType, tick float64, a float32) {
	src := skin.Familiar(realm)
	w, h := float64(src.Bounds().Dx()), float64(src.Bounds().Dy())
	k := 68 / max(w, h)
	x, y := 278., 126.
	if realm == data.LifeMagic || realm == data.SorceryMagic {
		y -= 15 + 3*math.Sin(tick*.058)
	}
	op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-w/2, -h)
	if realm != data.SorceryMagic {
		op.GeoM.Scale(-1, 1)
	}
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(x, y)
	op.GeoM = scale.ScaleGeom(op.GeoM)
	op.ColorScale.ScaleAlpha(a)
	dst.DrawImage(src, &op)
}

func labStar(dst *ebiten.Image, x, y, r float64, tint color.NRGBA, strength float64) {
	skin.Spark(dst, x, y, r, tint, strength)
	skin.Glow(dst, x, y, r*6, r*.35, skin.Cream, strength)
	skin.Glow(dst, x, y, r*.35, r*4, skin.Cream, strength)
}

// Project multi-strand ribbons around a vertical axis through the binding.
// Back arcs dim into the room. The closer arcs cross in front of the spell.
func bookVortex(dst *ebiten.Image, tint color.NRGBA, t, power, a float64, front bool) {
	lift := sceneEase(38, 107, t)
	for strand := range 2 + int(power) {
		for n := range 112 {
			z := float64(n) / 111
			angle := t*.074 + float64(strand)*math.Pi*2/float64(2+int(power)) - z*(3.6+lift*3.7)
			depth := math.Sin(angle)
			if (depth > 0) != front {
				continue
			}
			radius := (8 + math.Sin(z*2.2)*(36+power*4)) * (.45 + .55*sceneEase(8, 61, t))
			x := 160 + radius*math.Cos(angle)
			y := 125 - z*(27+lift*50) + depth*radius*.24
			energy := a * (.68 + .31*depth) * (.18 + .8*math.Pow(z, 3))
			skin.Glow(dst, x, y, 2.8, 2.3, tint, energy*.55)
			skin.Glow(dst, x, y, .77, .63, skin.Cream, energy*.94)
			if n == 111 {
				labStar(dst, x, y, 2.2+.75*depth, tint, energy*1.45)
			}
		}
	}
	for n := range 116 + int(power*25) {
		seed := float64(n) * 137.508
		age := math.Mod(t*(.006+.002*math.Cos(seed*3))+seed, 1)
		angle := seed + t*.061 + age*2.1
		depth := math.Sin(angle)
		if (depth > 0) != front {
			continue
		}
		r := (12 + math.Sin(seed*31)*9 + age*(44+power*7)) * (.55 + lift*.45)
		x := 160 + math.Cos(angle)*r
		y := 125 - age*(33+lift*75) + r*depth*.25
		size := (1.04 + .58*math.Cos(seed*1.27)) * (.92 + depth*.25)
		shine := (.75 + .35*math.Sin(seed+t*.17)) * math.Sin(age*math.Pi) * a
		if n%8 == 0 {
			labStar(dst, x, y, size, tint, shine)
		} else {
			skin.Spark(dst, x, y, size, tint, shine)
		}
	}
}

// The pulse starts under the outstretched hand, strikes the page and
// throws light back onto the figures. Rarer discoveries have extra arcs,
// a broader corona and longer-lived sparks, without lengthening the wait.
func drawLaboratory(dst *ebiten.Image, wizard setup.WizardCustom, sp spellbook.Spell, tick int, alpha float32) {
	t, a := float64(tick), float64(alpha)
	power := float64(sp.Rarity)
	tint := skin.SpellLight(sp.Magic)
	cast := sceneEase(0, 29, t)
	ignite := sceneEase(24, 68, t)
	flash := math.Exp(-math.Pow((t-76)/12, 2))
	rise := sceneEase(67, 117, t)
	pulse := .86 + .14*math.Sin(t*.11)
	strength := a * (.24 + .56*ignite + .26*flash)
	skin.Image(dst, skin.Laboratory(), image.Rect(0, 0, 320, 200), alpha)
	skin.Fill(dst, image.Rect(0, 0, 320, 200), color.NRGBA{1, 3, 17, 255}, alpha*float32(.32-.14*ignite))
	skin.Glow(dst, 67, 98, 108, 121, tint, strength*.64)
	skin.Glow(dst, 274, 97, 67, 64, tint, strength*.85)
	skin.Image(dst, skin.CastingWizard(wizard.Base), image.Rect(-10, 32, 124, 166), alpha)
	deskFamiliar(dst, wizard.FamiliarRealm(), t, alpha)
	skin.Glow(dst, 107, 106, 75, 75, tint, strength*.52*pulse)
	skin.Glow(dst, 249, 107, 46, 54, tint, strength*.42*pulse)
	// A twisting stream bridges the fingertips and the star on the page.
	for j := range 85 {
		u := float64(j) / 84
		p := math.Pi * u
		x, y := 114+46*u, 103+22*u-15*math.Sin(p)
		brightness := a * cast * (1 - sceneEase(38, 84, t)) * (1 - sceneEase(t, t+8, 29*u))
		y += math.Sin(u*14-t*.18) * math.Sin(p) * 3
		skin.Glow(dst, x, y, 4, 4, tint, .2*brightness)
		skin.Glow(dst, x, y, 1, 1, skin.Cream, .58*brightness)
	}
	labStar(dst, 114, 103, 2+2*pulse, tint, a*(.2+cast*(1-rise*.85)))
	skin.Glow(dst, 160, 125, 104+25*flash, 50+26*flash, tint, strength*(.35+.23*flash))
	skin.Glow(dst, 160, 121, 59, 76, tint, strength*.24)
	labStar(dst, 160, 125, 4+flash*6, tint, strength)
	bookVortex(dst, tint, t, power, strength, false)
	y := 122 - 55*rise
	skin.Glow(dst, 160, y, 66+power*6, 63+power*6, tint, strength*pulse*rise)
	// The crest lifts out of the page. The first shower expands radially
	// and falls under gravity, independently of the sustained vortex.
	if t > 74 {
		s := (t - 74) / 60
		for j := range 80 + int(power*22) {
			theta := float64(j) * 2.39996323
			life := s / (.57 + power*.1 + .47*math.Pow(math.Sin(theta*28), 2))
			if life >= 1 {
				continue
			}
			distance := (88 + 55*math.Sin(theta*13)) * s
			x := 160 + distance*math.Cos(theta)
			y := 114 + distance*math.Sin(theta) - 70*s + 55*s*s
			skin.Spark(dst, x, y, 1.8-life, tint, a*(1-life)*1.5)
		}
	}
	if rise > .1 {
		d := int(math.Round(23 * rise))
		cy := int(math.Round(y))
		skin.Orb(dst, skin.Charm(sp.Name, skin.School(sp.Magic)), image.Pt(160, cy), d, uint64(tick), alpha*float32(rise))
	}
	bookVortex(dst, tint, t, power, strength, true)
	skin.CaptionShade(dst, 121, alpha)
	textAlpha := alpha * float32(sceneEase(41, 86, t))
	skin.Center(dst, wizard.Name+" has learned", image.Rect(56, 153, 264, 166), 8.4, skin.Cream, textAlpha)
	skin.Center(dst, sp.DisplayName(), image.Rect(15, 164, 305, 185), 16, skin.Gold, textAlpha)
	skin.Center(dst, sp.Rarity.String()+"  ·  "+sp.Magic.String(), image.Rect(70, 184, 250, 197), 7.5, skin.Cream, textAlpha)
}
