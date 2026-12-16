package combat

import (
	_ "embed"
	"image/color"
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
)

//go:embed hd_magic.kage
var magicSource []byte

var magicShader = sync.OnceValue(func() *ebiten.Shader {
	s, err := ebiten.NewShader(magicSource)
	if err != nil {
		panic(err)
	}
	return s
})

type magicPass int

const (
	glowPass magicPass = iota
	coilPass
	shaftPass
	mistPass
	glassPass
	wavePass
	gatePass
	eclipsePass
	mudPass
	wrackPass
	crystalPass
	glintPass
	spiralPass
	faultPass
	basaltPass
	dispelPass
	maskPass
	trailPass
	fragmentPass
	cometPass
	plumePass
)

var (
	pearl     = color.NRGBA{248, 252, 255, 255}
	sun       = color.NRGBA{255, 224, 124, 255}
	ember     = color.NRGBA{255, 117, 26, 255}
	crimson   = color.NRGBA{255, 34, 47, 255}
	stormBlue = color.NRGBA{85, 168, 255, 255}
	ice       = color.NRGBA{120, 236, 255, 255}
	venom     = color.NRGBA{78, 247, 106, 255}
	violet    = color.NRGBA{184, 104, 255, 255}
)

func (e Effect) hue() color.NRGBA {
	switch e.Realm {
	case data.LifeMagic:
		return sun
	case data.SorceryMagic:
		return stormBlue
	case data.NatureMagic:
		return venom
	case data.ChaosMagic:
		return ember
	case data.DeathMagic:
		return violet
	}
	return pearl
}

func (g radiance) light(kind magicPass, tint color.NRGBA, t, w, h, seed float64) {
	if t <= 0 || (t >= 1 && kind != glowPass && kind != glintPass && kind != crystalPass && kind != trailPass) || w <= 0 || h <= 0 {
		return
	}
	g.pass(kind, tint, t, w, h, seed, 0)
}

func (g radiance) streak(dx, dy, width float64, c color.NRGBA, a float64) {
	if a <= 0 || (dx == 0 && dy == 0) {
		return
	}
	g.at(dx*.5, dy*.5).pass(trailPass, c, min(1, a), math.Hypot(dx, dy), width*5, 0, math.Atan2(dy, dx))
}

func (g radiance) pass(kind magicPass, tint color.NRGBA, t, w, h, seed, angle float64) {
	var op ebiten.DrawRectShaderOptions
	op.GeoM.Translate(-128, -128)
	op.GeoM.Scale(g.scale*w/256, g.scale*h/256)
	op.GeoM.Rotate(angle)
	op.GeoM.Translate(g.x, g.y)
	op.Uniforms = map[string]any{
		"Pattern": float32(kind), "Time": float32(t), "Seed": float32(seed),
		"Tint": []float32{float32(tint.R) / 255, float32(tint.G) / 255, float32(tint.B) / 255},
		"Size": []float32{float32(w), float32(h)},
	}
	g.dst.DrawRectShader(256, 256, magicShader(), &op)
}

func (g radiance) ring(rx, ry, width, phase, span float64, c color.NRGBA) {
	if rx <= 0 || width <= 0 || c.A == 0 {
		return
	}
	var path vector.Path
	n := max(5, int(math.Abs(span)*11))
	for i := 0; i <= n; i++ {
		a := phase + span*float64(i)/float64(n)
		x, y := g.pt(rx*math.Cos(a), ry*math.Sin(a))
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	g.rim(&path, width, c)
}

// A luminous stroke has a soft penumbra and a much thinner, brighter core.
// A single continuous path keeps the joints closed at high magnification.
func (g radiance) rim(path *vector.Path, width float64, c color.NRGBA) {
	a := float64(c.A) / 255
	for i, w := range [...]float64{4.2, 2.3, 1.06, .41} {
		hue := c
		if i == 3 {
			hue = pearl
		}
		var op vector.DrawPathOptions
		op.AntiAlias = true
		op.ColorScale.ScaleWithColor(luminous(hue, a*[...]float64{.10, .26, .83, .89}[i]))
		vector.StrokePath(g.dst, path, &vector.StrokeOptions{Width: float32(w * width * g.scale), LineJoin: vector.LineJoinRound, LineCap: vector.LineCapRound}, &op)
	}
}

func (g radiance) glint(r float64, c color.NRGBA, a float64) {
	if r > .04 {
		g.light(glintPass, c, min(1, a), 2.9*r, 4.2*r, 0)
	}
}

func (g radiance) diamond(r float64, c color.NRGBA, a float64) {
	if r > .04 {
		g.light(crystalPass, c, min(1, a), 3.5*r, 3.85*r, 0)
	}
}

// A fragment of stone, metal or splintered wood tumbles in its own
// local coordinates. The normals catch light from the upper left.
func (g radiance) chip(w, h, angle, t float64, c color.NRGBA) {
	g.pass(fragmentPass, c, t, 3.4*w, 3.4*h, angle, angle)
}

func (g radiance) sparks(t float64, c color.NRGBA, n int, w, h float64) {
	for i := range n {
		j := float64(i)
		u := math.Mod(t+j*.618034, 1)
		a := math.Sin(math.Pi*u) * math.Sin(t*math.Pi)
		x := math.Cos(j*2.399+t*1.7) * w * (.5 + .5*math.Sin(j*37))
		y := math.Sin(j*1.45)*w*.17 - h*u
		g.at(x, y).glint((.4+.21*float64(i%5))*a, c, a)
	}
}

func (g radiance) crest(name string, t float64, c color.NRGBA) {
	img := skin.Charm(name, nil)
	if img == nil {
		return
	}
	a := math.Sin(t * math.Pi)
	p := g.at(0, -15-7*t)
	p.light(glowPass, c, .48*a, 20, 20, 0)
	r := img.Bounds()
	k := (6.4 + 2.8*a) * g.scale / float64(max(r.Dx(), r.Dy()))
	var op ebiten.DrawImageOptions
	op.Filter = ebiten.FilterLinear
	op.GeoM.Translate(-float64(r.Dx())/2, -float64(r.Dy())/2)
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(p.x, p.y)
	op.ColorScale.ScaleAlpha(float32(a * a * .91))
	g.dst.DrawImage(img, &op)
}

func (e Effect) underfoot() bool {
	return e.Scope == Conjure || e.Name == "Cracks Call"
}

// g is the center of the victim's tile at ground level. Returning false
// marks a missing recipe and is a hard failure during graphics checks.
func (clock spellClock) draw(g radiance) bool {
	e := clock.clip
	if e.Name == "" {
		return false
	}
	if clock.tick < 0 || clock.tick >= e.Frames {
		return true
	}
	if clock.tick < e.Flight {
		return g.falling(e.Name, (float64(clock.tick)+.5)/float64(e.Flight))
	}
	t := (float64(clock.tick-e.Flight) + .5) / float64(e.Frames-e.Flight)
	switch e.Scope {
	case Blessing:
		return g.bless(e, t)
	case Affliction:
		return g.afflict(e, t)
	case Conjure:
		g.portal(e, t)
		return true
	case Support:
		return g.restore(e, t)
	case StrikeOne, StrikeArmy:
		return g.attack(e, t)
	case TerrainEffect:
		return g.terrainSpell(e, t)
	case Battlefield:
		return g.enchantField(e, t)
	}
	return false
}

// The five original realm gestures are extended by the individual
// spell. The crest is always secondary to the motion around the model.
func (g radiance) bless(e Effect, t float64) bool {
	c := e.hue()
	a := math.Sin(t * math.Pi)
	center := g.at(0, -7)
	switch e.Realm {
	case data.NatureMagic:
		center.light(wavePass, c, t, 46, 44, .29)
		g.sparks(t, c, 14, 13, 20)
	case data.SorceryMagic:
		g.sparks(t, ice, 32, 13, 23)
		center.light(glowPass, c, .45*a, 30, 34, 0)
	case data.ChaosMagic:
		center.at(0, -6).light(coilPass, crimson, t, 34, 42, .65)
		g.sparks(t, sun, 11, 10, 22)
	case data.LifeMagic:
		center.at(0, -3).light(shaftPass, sun, t, 54, 47, .34)
		g.sparks(t, pearl, 14, 10, 17)
	case data.DeathMagic:
		center.light(mistPass, c, t, 40, 34, .1)
		center.talons(t, c)
	default:
		return false
	}
	switch e.Name {
	case "Iron Skin", "Stone Skin", "Elemental Armor", "Holy Armor", "Invulnerability", "Magic Immunity", "Resist Magic", "Resist Elements", "Guardian Wind", "Spell Lock", "Righteousness":
		center.ward(e, t)
	case "Flight", "Giant Strength", "Heroism", "Lionheart":
		g.ascend(e, t)
	case "Eldritch Weapon", "Holy Weapon", "Flame Blade":
		// Three diagonal passes, ending in a flare at the tip.
		for j := range 3 {
			f := float64(j)
			u := min(1, max(0, 1.8*t-f*.28))
			p := center.at(-10+5*f, 6-3*f)
			p.streak(11*u, -14*u, .9, c, math.Sin(u*math.Pi))
			p.at(11*u, -14*u).glint(2.5, c, math.Sin(u*math.Pi))
		}
	case "True Sight":
		center.at(0, -5).ring(10, 4*a, .35, 0, 2*math.Pi, luminous(pearl, a))
		center.at(0, -5).star(3.5*a, sun, t, a)
	case "Haste":
		for i := range 9 {
			f := float64(i)
			p := center.at(18*math.Mod(t*2.5+.71*f, 1)-9, -7+1.7*f)
			p.at(-7, 2).streak(11, -3, .45, ice, a*.81)
			p.at(4, -1).glint(.83, pearl, a)
		}
	case "Invisibility", "Wraith Form":
		center.at(0, 10-19*t).light(glowPass, c, a, 31, 4.4, 0)
		center.light(glassPass, c, t, 32, 36, 2)
	case "Berserk", "Cloak of Fear":
		if e.Name == "Berserk" {
			c = crimson
		}
		center.light(wrackPass, c, t, 28, 32, 0)
	case "Immolation", "Chaos Channels":
		size := 25.
		if e.Name == "Chaos Channels" {
			size = 43
		}
		g.at(0, -3).flare(0, ember, t, size, 23)
	case "Regeneration", "Bless":
		for i := range 3 {
			u := math.Mod(t+float64(i)/3, 1)
			g.at(0, -16*u).ring(9, 3, .57, 0, math.Pi*2, luminous(c, math.Sin(u*math.Pi)*a))
		}
	default:
		return false
	}
	g.crest(e.Name, t, c)
	return true
}

func (g radiance) ward(e Effect, t float64) {
	c := e.hue()
	a := math.Sin(math.Pi * t)
	w := 11.
	n := 6
	switch e.Name {
	case "Iron Skin":
		c, n = ice, 8
	case "Stone Skin":
		c, n = color.NRGBA{211, 179, 115, 255}, 5
	case "Holy Armor":
		c = pearl
	case "Invulnerability":
		w, n = 15, 12
	case "Magic Immunity":
		c, n = violet, 11
	case "Resist Magic":
		w = 9
	case "Righteousness":
		n = 4
	case "Spell Lock":
		n = 3
	case "Guardian Wind":
		for i := range 5 {
			f := float64(i)
			g.at(0, -7+3*f).ring(13, 4, .62, t*15+f*3, 3.9, luminous(pearl, a*.75))
		}
		return
	}
	g.light(glassPass, c, t, w*3.1, 36, 0)
	for i := range n {
		u := float64(i)/float64(n)*2*math.Pi + t*3
		x, y := math.Cos(u), math.Sin(u)
		if e.Name == "Elemental Armor" || e.Name == "Resist Elements" {
			c = []color.NRGBA{ember, ice, venom}[i%3]
			if e.Name == "Elemental Armor" {
				w = 14
			}
		}
		p := g.at(x*w, y*8)
		if e.Name == "Spell Lock" {
			p.ring(4, 5, .7, t*6, 5.6, luminous(c, a))
		} else {
			p.at(-1.8*y, 1.8*x).streak(3.6*y, -3.6*x, .71, c, a)
			p.glint(1.46, c, a)
		}
	}
}

func (g radiance) ascend(e Effect, t float64) {
	a := math.Sin(math.Pi * t)
	h := 10 + 11*t
	for _, side := range []float64{-1, 1} {
		for i := range 7 {
			k := float64(i)
			p := g.at(side*(4+.9*k), -t*h*.61+3-.52*k)
			dx, dy := side*(2+k*.45)*a, -7*t-3*k*.33
			switch e.Name {
			case "Flight":
				dy -= math.Sin(t*10+k*.3) * 4
			case "Giant Strength":
				dx = side * 1.1
				dy = -h * .6
			case "Heroism":
				dx = side * 5
				dy = -k - 2
			case "Lionheart":
				dy = math.Cos(k*.45+t*6) * 6
			}
			p.streak(dx, dy, 1.05, e.hue(), a*.89)
			p.at(dx, dy).glint(.82, pearl, a)
		}
	}
}

// A swept shadow with five curved fingertips for the Death realm.
func (g radiance) talons(t float64, c color.NRGBA) {
	a := math.Sin(math.Pi * t)
	p := g.at(9-15*t, -9+12*t)
	shadow := color.NRGBA{29, 7, 51, 255}
	p.orb(4, luminous(shadow, .9*a))
	for i := range 5 {
		x := float64(i) - 2
		w := 1 + 1.68*t
		p.beam(x, 0, x*w+3, 4+.5*x, 1.48, luminous(shadow, a))
		p.beam(x*w+3, 4+.5*x, x*w+2, 8-x*x*.62, .96, luminous(shadow, a))
		p.at(x*w+2, 8-x*x*.62).glint(.71, c, a)
	}
}
