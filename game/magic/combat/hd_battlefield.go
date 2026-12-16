package combat

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
)

func (g radiance) portal(e Effect, t float64) {
	a := math.Pi * 2
	hue := e.hue()
	g.light(gatePass, ice, t, 36, 17, 0)
	for i := range 6 {
		u := a*float64(i)/6 + t*1.6
		v := u + a/3
		x, y := 12*math.Cos(u), 5.8*math.Sin(u)
		light := math.Sin(t * math.Pi)
		g.beam(x, y, 12*math.Cos(v), 5.8*math.Sin(v), .31, luminous(hue, light))
		g.at(x, y).glint(1.6, hue, light)
	}
	g.sparks(t, hue, 15, 13, 16)
}

func (g radiance) terrainSpell(e Effect, t float64) bool {
	a := math.Sin(t * math.Pi)
	switch e.Name {
	case "Disrupt":
		g.at(0, -4).flare(23, sun, t, 35, 33)
		for j := range 21 {
			f := float64(j)
			u := math.Max(0, t-.08*math.Mod(f, 3))
			p := g.at(21*math.Sin(f*4)*u, 59*u*u-(31+math.Mod(29*f, 26))*u-3)
			p.chip(.46+.21*float64(j%5), .6+.37*math.Sin(f), t*9+f, t, color.NRGBA{139, 106, 79, 255})
		}
	case "Earth to Mud":
		// The model retains the actual mud footprint. This is the
		// transient rain and advancing front around its center.
		g.light(mudPass, ember, t, 81, 42, 0)
		y := -24 - 4*a
		for i := range 12 {
			f := float64(i)
			p := g.at((f-5.5)*3*a, y+math.Cos(f*2.4)*2.2)
			p.light(glowPass, color.NRGBA{53, 65, 79, 255}, .8*a, 25, 16, 0)
			p.at(0, -1.4).orb((3+math.Sin(f*2.4))*a, luminous(color.NRGBA{100, 119, 141, 255}, .34*a))
		}
		for i := range 52 {
			f := float64(i)
			u := math.Mod(t*4+f*.618, 1)
			w := 18 * math.Sin(f*2.4)
			p := g.at(w-3*u, y+(29+6*math.Sin(4*f))*u)
			p.beam(0, 0, -.29, 2.59, .23, luminous(ice, a*.83))
			if u > .86 {
				p.ring(1.9, (u-.86)*5, .2, 0, math.Pi*2, luminous(pearl, a*.58))
			}
		}
	case "Wall of Fire", "Wall of Darkness", "Magic Vortex":
		// The moving walls and cyclone themselves have a separate,
		// persistent painter. Only the moment of arrival belongs here.
		g.light(wavePass, e.hue(), t, 42, 18, .3)
		g.sparks(t, e.hue(), 12, 17, 14)
	default:
		return false
	}
	return true
}

// Use the same sky, wall and vapor painters in both views.
func (g radiance) weather(kind skin.Phenomenon, width, height float64, tick uint64, opacity float32) {
	x, y, z := g.x/scale.ScaleAmount, g.y/scale.ScaleAmount, g.scale/scale.ScaleAmount
	skin.Atmosphere(g.dst, kind, x-width*z*.5, y, x+width*z*.5, y, height*z, 0, tick, opacity)
}

func (g radiance) enchantField(e Effect, t float64) bool {
	p := g.at(0, -8)
	a := math.Sin(math.Pi * t)
	switch e.Name {
	case "Entangle":
		for j := range 9 {
			f := float64(j)
			x, y := math.Cos(f*2.4)*10, math.Sin(f*2.4)*4
			for i := range 8 {
				k := float64(i)
				dx := 1.4 * math.Sin(k*1.4+f+3*t)
				dy := -1.23 * a
				g.beam(x, y, x+dx, y+dy, .88, luminous(color.NRGBA{36, 100, 44, 255}, a))
				if i%3 == 1 {
					g.beam(x, y, x-1.4*dx, y+dy, .65, luminous(venom, a))
				}
				x, y = x+dx, y+dy
			}
		}
	case "Call Lightning":
		// Charge only. The round events identify the actual victims.
		p.at(0, -15).light(mistPass, stormBlue, t, 45, 22, 3)
		p.at(-13, -15).arc(25, -2, math.Floor(17*t), ice, a, false)
		p.sparks(t, ice, 13, 12, 13)
	case "Mass Invisibility":
		p.light(glassPass, ice, t, 40, 38, 2)
		p.at(0, 10-25*t).light(glowPass, ice, a, 32, 4.2, 0)
		g.sparks(t, ice, 22, 14, 22)
	case "Blur":
		for i := range 3 {
			p.at((float64(i)-1)*5*a*math.Cos(7*t), 0).light(glassPass, stormBlue, t, 31, 39, 0)
		}
	case "Counter Magic":
		p.light(glassPass, stormBlue, t, 37, 39, 0)
		p.light(wavePass, ice, 1-t, 32, 35, 0)
	case "Disenchant Area", "Disenchant True":
		if e.Name == "Disenchant True" {
			p.light(wavePass, stormBlue, t, 42, 39, 1)
		}
		for j := range 13 {
			f := float64(j) - 6
			p.at(-12, f*.91+8).streak(24, -16, .73, pearl, a*(.58+.41*math.Sin(17*t+f)))
		}
	case "Metal Fires":
		for j := range 3 {
			x := (float64(j) - 1) * 8
			p.at(x, 1.4).flare(33, ember, t, 12, 37)
		}
		g.sparks(t, sun, 22, 13, 20)
	case "Warp Reality":
		p.light(coilPass, crimson, t, 38, 39, 1)
		p.light(wavePass, violet, 1-t, 44, 42, 2)
	case "Prayer", "High Prayer", "True Light":
		p.light(shaftPass, sun, t, 48, 49, 0)
		if e.Name == "True Light" {
			p.star(11, sun, t, a)
		} else {
			n := 1
			if e.Name == "High Prayer" {
				n = 3
			}
			for j := range n {
				u := math.Mod(t+float64(j)/3, 1)
				g.at(0, -20*u).ring(12, 4, .62, 0, math.Pi*2, luminous(pearl, a*math.Sin(u*math.Pi)))
			}
		}
	case "Mana Leak":
		for i := range 8 {
			f := float64(i)
			u := math.Mod(1.4*t+f*.618, 1)
			p.at(math.Sin(f*4)*10+8*u*u, -17*u).diamond(1.35, stormBlue, a*(1-u))
		}
		p.light(mistPass, violet, t, 26, 33, 1)
	case "Terror":
		p.light(mistPass, crimson, t, 38, 39, 2)
		for _, x := range []float64{-3.6, 3.6} {
			p.at(x, -6-3*t).beam(-x*.54, 0, x*.44, -1.25, 1.68, luminous(crimson, a))
		}
	case "Darkness":
		p.light(mistPass, violet, t, 46, 44, .4)
		p.light(eclipsePass, violet, t, 29, 28, 0)
	case "Black Prayer":
		p.light(mistPass, violet, t, 39, 39, 1)
		for i := range 3 {
			u := math.Mod(t+float64(i)/3, 1)
			p.at(0, 16*u-10).ring(11, 4, .54, t*7, 5.5, luminous(violet, a*math.Sin(math.Pi*u)))
		}
	case "Wrack":
		p.light(wrackPass, crimson, t, 40, 36, 1)
		for i := range 5 {
			f := float64(i)*math.Pi*.4 + t*3
			p.at(9*math.Cos(f), 8*math.Sin(f)).arc(-7*math.Cos(f), -7*math.Sin(f), f+t, crimson, .9*a, false)
		}
	default:
		return false
	}
	return true
}

// Affected side for the battlefield sweep. Some bonuses are conditional
// within an army. This is a cast cue, never a claim that a save failed.
func (e Effect) touches(friend bool) bool {
	switch e.Name {
	case "Disenchant Area", "Disenchant True", "Warp Reality", "Darkness", "True Light":
		return true
	case "Terror", "Entangle", "Wrack", "Mana Leak", "Black Prayer", "Call Chaos", "Death Spell", "Holy Word", "Flame Strike":
		return !friend
	default:
		return friend
	}
}

func (s *CombatScreen) fieldCast(dst *ebiten.Image, caster ArmyPlayer, effect Effect, tick int) {
	for _, army := range []*Army{s.Model.AttackingArmy, s.Model.DefendingArmy} {
		if !effect.touches(army.Player == caster) {
			continue
		}
		for _, u := range s.Model.controlledUnits(army) {
			if s.IsUnitVisible(u) {
				spellClock{effect, tick}.draw(s.atTile(dst, u.X, u.Y))
			}
		}
	}
}
