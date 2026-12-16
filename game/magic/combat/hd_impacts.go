package combat

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

// Bolts descend from the upper right. Doom Bolt falls vertically.
// Reproject the whole trajectory on a camera change so contact remains
// on the company, even at maximum zoom.
func (g radiance) falling(name string, t float64) bool {
	speed := t * (.81 + .19*t)
	d := math.Max(28, g.y/g.scale+4) * (1 - speed)
	dx := .81
	c, size := ember, 1.8
	switch name {
	case "Doom Bolt":
		dx, c, size = 0, crimson, 2.7
	case "Fireball":
		c, size = sun, 4.1
	case "Fire Bolt":
	case "Ice Bolt":
		c, size = ice, .92
	default:
		return false
	}
	p := g.at(d*dx, -7-d)
	p.light(glowPass, c, .95, size*7+6, size*7+6, 0)
	if name == "Ice Bolt" {
		// Crystal spear with a thread of freezing vapor and broken shards.
		p.beam(0, 0, 16*dx, -16, 1.1, luminous(stormBlue, .8))
		p.beam(0, 0, 13*dx, -13, .52, pearl)
		for i := range 12 {
			k := float64(i)
			u := math.Mod(t*32+k*2.4, 22)
			x := math.Sin(7*k+t*23) * u * .19
			p.at(u*dx+x, -u).glint(.5+.15*float64(i%3), c, 1-u/22)
		}
		p.glint(2.16, pearl, 1)
		return true
	}
	length := 12 + size*2.4
	if name != "Doom Bolt" {
		p.at(dx*length*.5, -length*.5).pass(cometPass, c, t, math.Hypot(1, dx)*1.25*length, size*4.7, size, math.Atan2(-1, dx))
	}
	for i := range 18 {
		k := float64(i)
		u := math.Mod(t*2.63+.618*k, 1)
		z := u * length
		x := u * size * 1.68 * math.Sin(k*33+4*t)
		q := p.at(dx*z+x, -z)
		if name == "Doom Bolt" {
			q.orb(size*(1-u*.8), luminous(c, .21+.67*(1-u)))
		} else {
			q.streak(dx*1.8, -1.8, .25+.1*float64(i%3), sun, .93*(1-u))
		}
	}
	if name == "Doom Bolt" {
		for _, x := range []float64{-2.5, 2.5} {
			p.beam(0, 1, x, -20, .84, crimson)
		}
		p.orb(1.76, color.NRGBA{105, 3, 21, 255})
		p.beam(0, 1, 0, -11, .5, pearl)
	} else {
		p.flare(0, ember, .41+.09*math.Sin(t*22), size*4.2, size*4.2)
		p.orb(size*.65, pearl)
	}
	return true
}

// A jagged discharge branches off the main channel and dims from
// the tips back to the trunk. The jagged path holds for several ticks
// rather than flashing to a different shape on every rendered frame.
func (g radiance) arc(x, y float64, seed float64, c color.NRGBA, amp float64, branch bool) {
	if amp <= 0 || (x == 0 && y == 0) {
		return
	}
	count := max(7, int(math.Hypot(x, y)*.52))
	w := .58
	if !branch {
		w = .31
	}
	var path vector.Path
	path.MoveTo(g.pt(0, 0))
	length := math.Hypot(x, y)

	for i := 1; i <= count; i++ {
		f := float64(i)
		t := f / float64(count)
		jitter := math.Sin(f*1.183+seed)*.52 + math.Cos(f*3.49+seed*4)*.23 + math.Sin(f*.48+seed*7)*.25
		d := math.Sin(math.Pi*t) * math.Min(6, length*.2) * jitter
		a, b := t*x-d*y/length, t*y+d*x/length
		path.LineTo(g.pt(a, b))
		if branch && i%7 == 3 && t < .83 {
			sign := 1.
			if i%14 == 3 {
				sign = -1
			}
			g.at(a, b).arc(sign*(6+5*math.Cos(f+seed)), 8+7*math.Sin(f*3), seed+f, c, amp*.78, false)
		}
	}
	g.rim(&path, w*1.89, luminous(c, amp))
}

func (g radiance) lightning(t float64, warp bool) {
	a := math.Sin(math.Pi * t)
	if warp {
		// Ten successively weaker surges in the same target column.
		u := t * 10
		for i := range 3 {
			f := float64(i)
			k := math.Floor(u) + 17*f
			p := g.at((f-1)*6, -.3)
			p.arc(4*math.Sin(k), -20+3*math.Cos(k), k, crimson, (.64+.36*math.Cos(u*math.Pi*2))*(1-.38*t)*math.Sqrt(a), false)
		}
		g.at(0, -8).light(glowPass, crimson, .5*a, 31, 38, 0)
		return
	}
	d := math.Max(29, g.y/g.scale+2)
	b := math.Min(1, t*8.2)
	glow := a * (.8 + .2*math.Cos(t*26))
	seed := math.Floor(t*7) * 1.314
	g.at(0, -6).arc((.33+.12*math.Sin(seed))*d*b, -d*b, seed, stormBlue, glow, true)
	g.light(glowPass, ice, glow, 44, 23, 0)
	g.at(0, -6).star(6.4, pearl, t, glow)
	g.sparks(t, ice, 11, 13, 15)
}

func (g radiance) attack(e Effect, t float64) bool {
	a := math.Sin(math.Pi * t)
	p := g.at(0, -7.2)
	switch e.Name {
	case "Mass Healing":
		return g.restore(e, t)
	case "Call Chaos":
		g.at(0, -13).light(coilPass, crimson, t, 40, 44, 1.37)
		p.light(wavePass, ember, t, 43, 35, 1)
	case "Fire Bolt", "Fireball", "Doom Bolt", "Ice Bolt", "Flame Strike":
		id, c, w, h, dy := 0, ember, 29., 29., 0.
		switch e.Name {
		case "Ice Bolt":
			id, c, w, h = 11, ice, 36, 36
		case "Doom Bolt":
			id, c, w, h = 5, crimson, 32, 34
		case "Fireball":
			id, w, h = 23, 49, 43
		case "Flame Strike":
			id, w, h, dy = 33, 38, 86, -18
		}
		p.at(0, dy).flare(id, c, t, w, h)
		p.star(3.7, c, t, a*.9)
		g.sparks(t, c, 13, w*.39, 19)
	case "Lightning Bolt", "Warp Lightning":
		g.lightning(t, e.Name == "Warp Lightning")
	case "Warp Wood":
		p.star(9*a, ember, t*3, a)
		for i := range 14 {
			f := float64(i)
			r, theta := 12*t, f*2.4
			x, y := r*math.Cos(theta), r*math.Sin(theta)-9*t+18*t*t
			q := p.at(x, y)
			q.chip(.47, 1.55, f+7*t, t, color.NRGBA{161, 99, 33, 255})
			q.glint(.78, sun, a)
		}
	case "Disintegrate":
		for i := range 87 {
			j := float64(i)
			u := math.Mod(j*.618+t, 1)
			z := math.Sin(j*7 + t*12)
			q := g.at(math.Cos(j*7+t*12)*(9-4*t), -24*u+z*3)
			q.beam(0, -.5, 0, 1.2, .50, luminous(crimson, a*.69))
			q.glint(.78, sun, (.65+.35*z)*a)
		}
		p.light(wrackPass, ember, t, 25, 33, 4)
	case "Star Fires":
		p.light(eclipsePass, pearl, t, 33, 33, 0)
		for i := range 9 {
			f := float64(i)*2.4 + t*3
			p.at(math.Cos(f)*8*a, math.Sin(f)*8*a).glint(1.8, pearl, a)
		}
	case "Psionic Blast":
		for i := range 3 {
			u := (t - .11*float64(i)) * 1.29
			p.light(wavePass, stormBlue, u, 40, 40, .1)
		}
		p.star(3, ice, t, a)
	case "Petrify":
		g.at(0, -8).light(basaltPass, venom, t, 28, 25, 0)
	case "Cracks Call":
		g.light(faultPass, venom, t, 47, 28, 0)
	case "Dispel Evil", "Holy Word":
		p.light(shaftPass, pearl, t, 45, 49, 3)
		n := 3
		if e.Name == "Holy Word" {
			n = 8
			p.light(wavePass, sun, t, 41, 41, .1)
		}
		for i := range n {
			f := float64(i)
			p.at(7*a*math.Sin(f*5), -8+5*math.Mod(f, 4)-t*6).diamond(2.8*a, pearl, .89*a)
		}
	case "Life Drain", "Word of Death", "Death Spell":
		if e.Name != "Life Drain" {
			p.light(mistPass, violet, t, 41, 38, 2)
			p.talons(t, violet)
			if e.Name == "Death Spell" {
				p.light(wavePass, violet, t, 41, 41, .9)
			}
		}
		p.diamond(4*a, violet, a)
		for i := range 5 {
			u := math.Mod(.25*float64(i)+t*1.3, 1)
			x := (float64(i) - 2) * 3.5 * u
			if e.Name == "Life Drain" {
				x = math.Sin(u*16) * u * 1.4
			}
			p.at(x, -16*u).diamond(1.45, violet, a*(1-u))
		}
	case "Banish":
		p.light(wavePass, pearl, 1-t, 37, 37, .04)
		p.diamond(a*9, pearl, a)
		p.ring(8*a, 8*a, .55, 0, math.Pi*2, luminous(ice, a))
	default:
		return false
	}
	return true
}

func (g radiance) afflict(e Effect, t float64) bool {
	a := math.Sin(t * math.Pi)
	p := g.at(0, -8)
	switch e.Name {
	case "Warp Creature":
		g.at(0, -13).light(coilPass, crimson, t, 34, 43, .15)
		for j := range 22 {
			u := math.Mod(t+float64(j)*.618, 1)
			theta := u*30 - 16*t
			g.at(9*math.Cos(theta), -27*u+2.8*math.Sin(theta)).glint(.85, sun, math.Sin(math.Pi*u)*a)
		}
		// A few leading sparks follow the climbing front. Avoid a
		// level hoop here, which can obscure the slope of the coil.
		for j := range 3 {
			u := t*14 + float64(j)*2.094
			p.at(9*math.Cos(u), 6-24*math.Min(1, t*2.3)+2.6*math.Sin(u)).glint(1.43, sun, a)
		}
	case "Shatter":
		g.at(0, -11).light(coilPass, crimson, t, 32, 40, .9)
		for j := range 21 {
			theta := float64(j) * 2.4
			r := float64(11+j%6) * t
			q := p.at(math.Cos(theta)*r, math.Sin(theta)*r+16*t*t-9*t)
			q.chip(.65, 1.8, theta+t*12, t, stormBlue)
			q.glint(.98, pearl, a*.67)
		}
	case "Web":
		p.light(wavePass, venom, t, 36, 34, 0)
		p.web(math.Min(1, t*1.43))
	case "Possession", "Black Sleep", "Weakness":
		p.light(mistPass, violet, t, 38, 36, 1)
		if e.Name == "Possession" {
			p.at(0, -6*t).light(maskPass, violet, t, 27, 28, 0)
		} else {
			p.talons(t, violet)
			if e.Name == "Black Sleep" {
				p.ring(9, 4*(1-t), .75, 0, 2*math.Pi, luminous(violet, a))
			} else {
				g.sparks(t, violet, 14, 13, 15)
			}
		}
	case "Vertigo":
		p.light(spiralPass, stormBlue, t, 36, 36, 0)
	case "Confusion":
		for i := range 12 {
			f := float64(i)
			theta := 2.4*f + t*7
			p.at(math.Cos(theta)*10, math.Sin(theta)*5-6+2*math.Sin(f+t*15)).glint(1.7, ice, a)
		}
	case "Mind Storm":
		p.light(wrackPass, stormBlue, t, 32, 35, 0)
		for i := range 5 {
			f := float64(i)
			p.at(6*math.Cos(f*2.4), 0).arc(math.Sin(f+t*9)*7, -18, f+math.Floor(t*10), ice, a, false)
		}
	case "Creature Binding":
		p.light(glassPass, stormBlue, t, 37, 37, 0)
		for j := range 4 {
			g.at(0, -3-4*float64(j)).ring(15-9*t, 3, .55, t*9, 5, luminous(ice, a))
		}
		g.sparks(t, ice, 16, 9, 18)
	default:
		return false
	}
	if e.Realm != data.ChaosMagic && e.Name != "Web" && e.Name != "Vertigo" {
		g.crest(e.Name, t, e.hue())
	}
	return true
}

func (g radiance) restore(e Effect, t float64) bool {
	p := g.at(0, -7)
	a := math.Sin(t * math.Pi)
	switch e.Name {
	case "Healing", "Mass Healing":
		p.light(shaftPass, sun, t, 50, 48, 1)
		g.sparks(t, sun, 20, 9, 24)
		for i := range 5 {
			f := float64(i) * 2.4
			p.at(math.Cos(f)*9*(1-t), math.Sin(f)*9*(1-t)).glint(2, pearl, a)
		}
	case "Recall Hero", "Word of Recall":
		c := e.hue()
		p.light(wavePass, c, 1-t, 40, 40, .06)
		g.sparks(t, c, 18, 14, 23)
		g.at(0, -22*t).ring(11*a, 4*a, .81, 0, math.Pi*2, luminous(c, a))
	case "Dispel Magic", "Dispel Magic True":
		c := ice
		if e.Name == "Dispel Magic True" {
			c = stormBlue
			p.light(wavePass, c, t, 39, 39, .1)
		}
		g.light(glowPass, c, .8*a, 35, 15, 0)
		p.light(dispelPass, c, t, 31, 37, 0)
	default:
		return false
	}
	return true
}
