package game

import (
	"image/color"
	"math"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
)

// A localized storm behind the lectern. Bolts fork from a stationary
// storm front, while wind carries the foliage out across the foreground.
func (c invocation) squall() {
	moss := color.NRGBA{108, 196, 45, 255}
	for i := range 37 {
		s := float64(i) * 3.91
		x := 170 + 56*math.Sin(s+c.t*.008)
		y := 6 + 17*math.Cos(s*4+c.t*.01)
		skin.Mist(c.dst, x, y, 39, 31, color.NRGBA{21, 40, 53, 255}, .78)
		skin.Glow(c.dst, x, y+7, 24, 12, c.color, .08+c.flare*.08)
	}
	for i := 0; i < 77+int(72*c.power); i++ {
		s := float64(i) * 7.91
		u := math.Mod(.041*c.t+s, 1)
		x := 172 + 68*math.Sin(s*12) - u*18
		y := 6 + u*83
		c.ray(x, y, x-1.24, y+4, .22, skin.Cream, .45*math.Sin(math.Pi*u))
	}
	for i := 0; i < 1+int(3*c.power); i++ {
		n := float64(i)
		// All storms break on the brass accent. Rarer spells also
		// get earlier flashes on the preceding chords.
		v := (c.t + DiscoveryFade - DiscoveryPeak + 106.4*n) / 4.3
		amp := math.Exp(-v * v)
		if amp < .02 {
			continue
		}
		sign := 1. - 2*float64(i%2)
		x, y := 171+sign*(38+5*n), 7.
		skin.Glow(c.dst, x, y, 35, 42, c.color, amp)
		for j := range 21 {
			u := float64(j)
			dx := 5*math.Cos((u+1)*(37.1+n)) - .64*sign
			c.ray(x, y, x+dx, y+3.5, 1.7, c.color, amp*.42)
			c.ray(x, y, x+dx, y+3.5, .6, skin.Cream, amp)
			if j == 5 || j == 10 {
				for k := range 7 {
					d := float64(k)
					c.ray(x+d*1.45*sign, y+d*2, x+(d+1)*1.45*sign, y+(d+1)*2, .35, skin.Cream, amp*(1-d/7))
				}
			}
			x += dx
			y += 3.5
		}
	}
	for i := range 26 {
		s := float64(i) * .618034
		u := math.Mod(c.t*.01+s, 1)
		a := u*14 + 9*s
		x, y := 171+math.Sin(a)*(24+42*u), 139-112*u+8*math.Cos(a)
		blade := 1.5 * math.Sin(3*a)
		c.ray(x-blade, y+1, x+blade, y-1, 1.1, moss, .85)
		c.ray(x-blade, y+1.6, x+blade, y-.4, .36, skin.Gold, .81)
	}
}

// Glowing slag breaks from a central plume. The arcs accelerate on the
// descent. A cooling ember has a dark rim and trails hot particles.
func (c invocation) cinders() {
	for i := 0; i < 37+int(45*c.power); i++ {
		s := float64(i) * 2.399963
		age := math.Mod(.016*c.t+.382*float64(i), 1)
		speed := (28 + 51*c.power) * math.Sin(s)
		peak := (42 + 48*c.power) * (1 + .43*math.Cos(3.8*s))
		path := func(u float64) (float64, float64) { return 171 + speed*u, 137 - 4*peak*u*(1-u) + 21*u }
		k := (1.25 + .78*math.Cos(2.13*s)) * (1 - age*.62)
		for j := range 9 {
			u := age - .009*float64(j)
			if u < 0 {
				break
			}
			x, y := path(u)
			skin.Glow(c.dst, x, y, 3*k, 3*k, c.color, .54*(1-float64(j)/9))
		}
		x, y := path(age)
		skin.Mist(c.dst, x, y, 2.5*k, 2.5*k, groundShadow, .91)
		skin.Spark(c.dst, x, y, k, skin.Gold, 1.41-age)
	}
}

func (c invocation) miasma() {
	// A lunar shadow transits the column as low fog spills from the plinth.
	x, y := 171., 48-6*math.Sin(c.t*.05)
	r := 11 + 8*c.power
	for j := range 76 {
		angle := float64(j) * math.Pi / 38
		g := .67 + .29*math.Cos(angle*7+c.t*.13)
		skin.Glow(c.dst, x+r*math.Cos(angle), y+r*math.Sin(angle), 4, 4, c.color, g)
	}
	for range 9 {
		skin.Mist(c.dst, x, y, r*1.32, r*1.32, color.NRGBA{5, 2, 13, 255}, 1)
	}
	for i := range 108 {
		s := float64(i) * 2.399963
		u := math.Mod(c.t*.007+.618034*float64(i), 1)
		sign := 1. - 2*float64(i%2)
		x := 171 + sign*(12+u*(81+53*c.power)) + 8*math.Sin(s*13+c.t*.06)
		y := 169 + 11*math.Cos(s) - 24*u*u + 6*math.Sin(s*4+u*9)
		strength := .52 * math.Sin(math.Pi*u)
		skin.Mist(c.dst, x, y, 34, 12, color.NRGBA{13, 6, 31, 255}, strength)
		skin.Mist(c.dst, x, y-6, 23, 8, color.NRGBA{112, 92, 134, 255}, strength*.48)
	}
}

func (c invocation) sunrise() {
	for i := range 37 {
		s := float64(i) * 2.399963
		theta := .55 * math.Sin(s+c.t*.011)
		a := .66 + .3*math.Sin(s*4+c.t*.1)
		// An elongated beam broken into short, feathered sections.
		for j := range 19 {
			y := float64(j) * 8
			skin.Glow(c.dst, 171+(137-y)*theta, y, 2.96, 21, c.color, .113*a*(1+c.power))
		}
	}
	for i := range 19 {
		u := math.Mod(c.t*.006+float64(i)*.618034, 1)
		s := float64(i) * 2.39
		x := 171 + 56*math.Cos(s) + 13*math.Sin(9*u+s)
		y := 137 * u
		for j := range 11 {
			k := float64(j) / 10
			skin.Glow(c.dst, x+k*3, y+4*k*k+1.3*math.Cos(s+c.t*.085)*k, 2*math.Sin(k*math.Pi), 1.46, skin.Cream, .57)
		}
	}
}

func (c invocation) prism() {
	for i := 0; i < 5+int(6*c.power); i++ {
		u := math.Mod(.009*c.t+.618034*float64(i), 1)
		a := float64(i)*3.76 + c.t*.041
		x, y := 171+(36+19*c.power)*math.Cos(a), 143-136*u
		shine := math.Sin(math.Pi * u)
		dx := math.Cos(a*4) * 5
		for _, s := range []float64{-1, 1} {
			c.ray(x, y-8, x+s*dx, y, .4, c.color, shine)
			c.ray(x+s*dx, y, x, y+8, .31, skin.Cream, shine)
		}
		skin.Glow(c.dst, x, y, 7, 12, c.color, shine*.95)
		labStar(c.dst, x, y-8, 1.39, c.color, shine)
	}
}

// A celestial sphere assembles above the book. Each additional Arcane
// rarity adds one inclined orbit. Split at the nodes so the column
// occludes the far arcs and the near stars cross in front of it.
func (c invocation) armillary(near bool) {
	if c.realm != data.ArcaneMagic || c.power == 0 {
		return
	}
	for i := range int(math.Round(c.power * 3)) {
		n := float64(i)
		bloom := sceneEase(14+n*106, 48+n*106, c.t)
		if bloom == 0 {
			continue
		}
		spin := 1. - 2*float64(i%2)
		phase := c.t*(.063+.013*n)*spin + 1.72*n
		r := (42 + 9*n) * bloom
		y := 128 - (37+n*17)*bloom - 5*math.Sin(.041*c.t)
		tilt := .45*math.Sin(.035*c.t+1.8*n) + .1*n
		co, si := math.Cos(tilt), math.Sin(tilt)
		point := func(a float64) (float64, float64) {
			u, v := r*math.Cos(a), r*.32*math.Sin(a)
			return 171 + co*u - si*v, y + si*u + co*v
		}
		for j := range 150 {
			a := math.Pi * (float64(j) + .5) / 150
			if !near {
				a += math.Pi
			}
			x, z := point(a)
			trail := math.Mod(spin*(phase-a)+8*math.Pi, 2*math.Pi)
			light := bloom * (.07 + 1.26*math.Exp(-1.08*trail)) * (.74 + .26*math.Sin(a))
			skin.Glow(c.dst, x, z, 3.9, 3.9, c.color, .43*light)
			skin.Glow(c.dst, x, z, 1.24, 1.24, skin.Cream, light)
			if j%11 == 0 {
				skin.Spark(c.dst, x, z, .8+.44*math.Cos(a*31), skin.Gold, bloom*(.4+light))
			}
		}
		if (math.Sin(phase) > 0) == near {
			x, z := point(phase)
			skin.Glow(c.dst, x, z, 14, 14, c.color, bloom)
			labStar(c.dst, x, z, 3+.68*math.Sin(3*phase), skin.Cream, bloom)
		}
	}
}
