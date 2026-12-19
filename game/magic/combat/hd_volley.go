package combat

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// A projectile carries its own appearance. Multiple directions, wall shots
// and Haste salvos must not depend on which texture was drawn most recently.
type volley struct {
	kind units.Missile
	span float64
	hit  uint64
}

func (c *CombatScreen) drawVolley(dst *ebiten.Image, p *Projectile) bool {
	if p.shot.kind == units.NoMissile {
		return false
	}
	t, burst := 1., 0.
	if p.Exploding {
		// Classic impacts have a single exposure, lasting up to five ticks.
		burst = .45 // still frames can be previewed without advancing combat
		if p.shot.hit > 0 && c.Counter >= p.shot.hit {
			burst = min(.94, .16+float64(c.Counter-p.shot.hit)*.18)
		}
	} else if p.shot.span > 0 {
		t = max(0, 1-math.Hypot(p.TargetX-p.X, p.TargetY-p.Y)/p.shot.span)
	}
	c.paintVolley(dst, p.shot, p.X, p.Y, p.Angle, t, burst)
	return true
}

// Only physical shots arc. Bend the painted trajectory and rotate the shaft
// along its tangent without changing travel time, hit rolls or target scatter.
func (v volley) curve(angle, scale, t float64) (float64, float64) {
	switch v.kind {
	case units.Arrow, units.SlingStone, units.Rock:
		if v.span > 0 {
			h := min(10*scale, .135*v.span)
			s, cos := math.Sincos(angle)
			return -4 * h * t * (1 - t), math.Atan2(s*v.span-4*h*(1-2*t), cos*v.span)
		}
	}
	return 0, angle
}

func (c *CombatScreen) paintVolley(dst *ebiten.Image, v volley, x, y, angle, t, burst float64) {
	lift, angle := v.curve(angle, c.CameraScale, t)
	g := radiance{dst, x * scale.ScaleAmount, (y + lift) * scale.ScaleAmount, scale.ScaleAmount * c.CameraScale}
	phase := float64(c.Counter)*.39 + .05*v.span
	if burst > 0 {
		g.volleyImpact(v.kind, burst, angle)
		return
	}
	dy, dx := math.Sincos(angle)
	at := func(u, w float64) radiance { return g.at(dx*u-dy*w, dy*u+dx*w) }
	line := func(a, b, d, e, w float64, col color.NRGBA) {
		g.beam(dx*a-dy*b, dy*a+dx*b, dx*d-dy*e, dy*d+dx*e, w, col)
	}
	switch v.kind {
	case units.Arrow:
		wood := color.NRGBA{65, 32, 21, 255}
		line(-6, 0, .8, 0, .67, wood)
		line(-5.7, -.1, 0, -.1, .21, sun)
		for _, side := range []float64{-1, 1} {
			line(-4.7, 0, -6, .55*side, .34, pearl)
			line(-.49, .56*side, 1, 0, .45, pearl)
		}
	case units.Rock, units.SlingStone:
		r := 1.8
		if v.kind == units.SlingStone {
			r = .83
		}
		g.orb(r, color.NRGBA{57, 36, 31, 255})
		g.chip(.94*r, .82*r, phase*.63, .5, color.NRGBA{196, 166, 133, 255})
	case units.Lightning:
		g.arc(-11*dx, -11*dy, phase, stormBlue, 1, false)
		at(-2, 0).arc(-4*dx+dy*2, -4*dy-dx*2, -phase, ice, .58, false)
		g.glint(1.6, ice, 1)
	case units.Fireball:
		// The comet shader's hot end is on the left.
		at(-4, 0).pass(cometPass, sun, phase*.24, 12, 6, 0, angle+math.Pi)
		g.light(glowPass, ember, 1, 7, 7, 0)
		g.orb(1.1, sun)
		g.glint(1.5, pearl, 1)
		for j := range 3 {
			u := math.Mod(phase*.19+float64(j)*.31, 1)
			at(-u*8, (1+u)*math.Sin(u*7+float64(j)*2)).glint(.64, sun, 1-u)
		}
	case units.IceBolt:
		for i := -1; i <= 1; i++ {
			a := float64(i)
			at(-9+math.Abs(a)*2, a*.75).streak((9-math.Abs(a)*2)*dx, (9-math.Abs(a)*2)*dy, .64, ice, .88)
		}
		g.pass(crystalPass, ice, 1, 4.8, 3.6, 0, angle)
		g.star(1.75, pearl, phase, 1)
	case units.Illusion:
		g.light(glowPass, color.NRGBA{23, 65, 255, 255}, 1, 12, 12, 0)
		g.light(glassPass, stormBlue, .5+.26*math.Sin(phase), 9, 9, 0)
		g.star(2.35, stormBlue, phase, 1)
	case units.DeathBolt:
		amethyst := color.NRGBA{190, 37, 255, 255}
		at(-6, 0).streak(dx*6, dy*6, 1.04, amethyst, .87)
		g.light(glowPass, amethyst, .95, 10, 10, 0)
		g.orb(1.53, color.NRGBA{46, 5, 69, 255})
		g.light(glassPass, amethyst, .5+.23*math.Sin(phase), 5.5, 5.5, 0)
	case units.HolyStar:
		g.light(glowPass, ice, .73, 8, 8, 0)
		g.glint(2.65+.39*math.Sin(phase), ice, 1)
	case units.DarkElfBolt:
		for i := range 4 {
			a := phase*.38 + float64(i)*math.Pi/2
			at(math.Cos(a)*2.1, math.Sin(a)*1.32).glint(1.2+.32*math.Sin(2*a), violet, 1)
		}
	case units.Shimmer:
		g.glint(1.78+.38*math.Sin(phase), stormBlue, 1)
		at(-1.5, .46*math.Sin(phase)).glint(.8, ice, .7)
	}
}

func (g radiance) volleyImpact(kind units.Missile, t, angle float64) {
	tint := ice
	switch kind {
	case units.Arrow:
		s, d := math.Sincos(angle)
		g.beam(-2*d, -2*s, d, s, .47, color.NRGBA{67, 34, 19, 255})
		g.glint(1.5, sun, 1-t)
		return
	case units.Rock, units.SlingStone:
		r := 1.
		if kind == units.SlingStone {
			r = .58
		}
		for i := range 7 {
			s, d := math.Sincos(float64(i) * 2.4)
			size := r * (.28 + .15*float64(i%3))
			g.at(5*r*t*d, r*t*(5*s+3*t)).chip(size, size, float64(i)+t*5, t, color.NRGBA{177, 148, 128, 255})
		}
		return
	case units.Lightning:
		for i := range 4 {
			s, d := math.Sincos(angle + float64(i)*1.68)
			g.arc(d*(2+4*t), s*(2+4*t), float64(i)+t*9, stormBlue, 1-t, false)
		}
		g.glint(2.3, ice, 1-t)
		return
	case units.Illusion:
		tint = stormBlue
	case units.DeathBolt, units.DarkElfBolt:
		tint = violet
	case units.Fireball:
		tint = ember
	}
	switch kind {
	case units.Illusion, units.DeathBolt:
		g.light(wavePass, tint, t, 12, 12, 1)
	case units.Fireball, units.IceBolt:
		g.star(3.5, tint, t, 1-t)
		g.light(glowPass, tint, 1-t, 11, 11, 0)
	}
	for i := range 10 {
		f := float64(i)
		s, d := math.Sincos(f*2.4 + angle)
		r := (2.5 + float64(i%4)) * math.Sqrt(t)
		spark := g.at(d*r, s*r)
		switch kind {
		case units.Fireball, units.IceBolt:
			g.at(d*r*.29, s*r*.29).streak(d*r, s*r, .34, tint, 1-t)
		case units.Illusion, units.DeathBolt:
			spark.glint(.76, tint, 1-t)
		default:
			spark.glint(.6+.42*math.Cos(f*3.8), tint, 1-t)
		}
	}
}
