package combat

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

// The simulation still consumes the original animation. Use its frame identity
// to supply a drawing style locally, so damage and status callbacks run on the
// same tick in both editions.
func (combat *CombatScreen) impactFrames(index int) ([]*ebiten.Image, error) {
	return combat.tagImpact("cmbtfx.lbx", index)
}

func (combat *CombatScreen) curseFrames(index int) ([]*ebiten.Image, error) {
	return combat.tagImpact("resource.lbx", index)
}

// RESOURCE curse indexes 79 and 81 are outside CMBTFX's range.
func (combat *CombatScreen) tagImpact(archive string, index int) ([]*ebiten.Image, error) {
	images, err := combat.ImageCache.GetImages(archive, index)
	if err == nil && scale.HD {
		if combat.impactStyles == nil {
			combat.impactStyles = make(map[*ebiten.Image]int)
		}
		for _, img := range images {
			combat.impactStyles[img] = index
		}
	}
	return images, err
}

type radiance struct {
	dst         *ebiten.Image
	x, y, scale float64
}

func (g radiance) pt(u, v float64) (float32, float32) {
	return float32(g.x + u*g.scale), float32(g.y + v*g.scale)
}

func (g radiance) beam(u, v, a, b, width float64, c color.NRGBA) {
	x, y := g.pt(u, v)
	x2, y2 := g.pt(a, b)
	vector.StrokeLine(g.dst, x, y, x2, y2, float32(width*g.scale), c, true)
}

func (g radiance) orb(r float64, c color.NRGBA) {
	if r <= 0 {
		return
	}
	x, y := g.pt(0, 0)
	vector.FillCircle(g.dst, x, y, float32(g.scale*r), c, true)
}

func luminous(c color.NRGBA, a float64) color.NRGBA {
	c.A = uint8(255 * min(1, max(0, a)))
	return c
}

func (g radiance) star(r float64, hue color.NRGBA, t, alpha float64) {
	for i := 10; i >= 1; i-- {
		f := float64(i) * .1
		g.orb(r*f, luminous(hue, (1.1-f)*.195*alpha))
	}
	for k := range 12 {
		a := float64(k)*math.Pi/6 + .14*math.Sin(t*6)
		dx, dy := math.Cos(a), math.Sin(a)
		d := r * (.39 + .69*float64((k+1)%3)/2)
		if k%3 == 0 {
			d = r * 1.46
		}
		for m := range 3 {
			f := float64(m) / 3
			g.beam(0, 0, d*dx*(1-f), d*dy*(1-f), .16+.53*f, luminous(hue, alpha*(1-.47*f)))
		}
	}
	g.orb(.207*r, luminous(color.NRGBA{255, 254, 238, 255}, alpha))
	g.orb(.097*r, luminous(color.NRGBA{255, 255, 255, 255}, alpha))
}

func (g radiance) at(u, v float64) radiance {
	g.x += u * g.scale
	g.y += v * g.scale
	return g
}

func (g radiance) web(t float64) {
	r := 16 * t
	p := func(j float64, r float64) (float64, float64) {
		return r * math.Cos(j*math.Pi/5), r * .72 * math.Sin(j*math.Pi/5)
	}
	silk := color.NRGBA{239, 244, 255, 219}
	for i := range 10 {
		u, v := p(float64(i), r)
		g.beam(0, 0, u, v, .30, silk)
		for j := 1; j <= 4; j++ {
			r := r * float64(j) * .25
			x, y := p(float64(i), r)
			a, b := p(float64(i)+.5, r*.82)
			h, k := p(float64(i)+1, r)
			g.beam(x, y, a, b, .21, silk)
			g.beam(a, b, h, k, .21, silk)
		}
	}
}

// Center a flash on the body, leaving fractures and summoning rings at the
// feet. Unlike the source bitmap most of the effect is not transparent margin.
func (combat *CombatScreen) impactCenter(p *Projectile, ground bool) radiance {
	x, y := p.X, p.Y
	if u := p.Target; u != nil && p.Exploding {
		m := combat.GetCameraMatrix()
		x, y = m.Apply(float64(u.X), float64(u.Y))
		if !ground {
			height := 7.25
			if u.Unit != nil && u.IsFlying() {
				height = 10.5
			}
			y -= height * combat.CameraScale
		}
	}
	return radiance{nil, x * scale.ScaleAmount, y * scale.ScaleAmount, scale.ScaleAmount * combat.CameraScale}
}

func (combat *CombatScreen) groundEffect(p *Projectile) bool {
	if !p.Exploding || p.Explode == nil || len(p.Explode.Frames) == 0 {
		return false
	}
	style := combat.impactStyles[p.Explode.Frame()]
	return style == 1 || style == 15 || style == 22
}

func (combat *CombatScreen) drawImpact(dst *ebiten.Image, p *Projectile, frame *ebiten.Image) bool {
	id, ok := combat.impactStyles[frame]
	if !ok {
		return false
	}
	g := combat.impactCenter(p, id == 1 || id == 15 || id == 22)
	g.dst = dst
	hue := color.NRGBA{255, 147, 58, 255}
	switch id {
	case 3, 5, 6, 8, 16, 17, 19, 20, 21, 24, 26:
		hue = color.NRGBA{188, 139, 255, 255}
	case 9, 10:
		hue = color.NRGBA{255, 222, 117, 255}
	case 11, 12, 22:
		hue = color.NRGBA{134, 229, 255, 255}
	case 2, 13, 15:
		hue = color.NRGBA{177, 235, 122, 255}
	}
	if !p.Exploding {
		for i := range 14 {
			k := float64(i)
			tail := g.at(-math.Cos(p.Angle)*k, -math.Sin(p.Angle)*k)
			tail.orb((15-k)*.20, luminous(hue, .7-.049*k))
		}
		g.star(3, hue, float64(combat.Counter)*.025, 1)
		return true
	}
	if p.Explode == nil || len(p.Explode.Frames) == 0 {
		return false
	}
	t := (float64(p.Explode.CurrentFrame) + (.5+float64(combat.Counter%5))/5) / float64(len(p.Explode.Frames))
	alpha := math.Sin(math.Pi * t)
	if spell := impactSigils[id]; spell != "" {
		g.sigil(spell, hue, t)
	}
	switch id {
	case 0, 5, 11, 23, 33:
		w, h, y := 25., 25., 0.
		switch id {
		case 5, 11:
			w, h = 34, 34
		case 23:
			w, h, y = 45, 38, -3
		case 33:
			w, h, y = 38, 86, -20
		}
		g.at(0, y).flare(id, hue, t, w, h)
		g.star(3.1, hue, t, .83*alpha)
	case 2, 4, 6, 8, 12, 16, 17, 19, 20, 21, 26:
		g.orbit(hue, t, alpha, id)
	case 79:
		// Shatter bursts into two-tone facets and falls under gravity.
		ice := color.NRGBA{191, 229, 255, 255}
		g.star(7*(1-t), ice, t, alpha)
		for j := range 21 {
			a := float64(j) * 2.4
			r := float64(11+j%6) * t
			q := g.at(math.Cos(a)*r, math.Sin(a)*r+16*t*t-9*t)
			dx, dy := math.Cos(a+t*12), math.Sin(a+t*12)
			q.beam(-dx, -dy, dx, dy, 1.03, luminous(color.NRGBA{80, 116, 171, 255}, alpha))
			q.beam(-dx, -dy, dx+.38*dy, dy-.38*dx, .47, luminous(ice, alpha))
		}
	case 81:
		// Warp Creature twists two contracting helices around the target.
		for k, hue := range []color.NRGBA{{247, 105, 171, 255}, {180, 130, 246, 255}} {
			for j := range 42 {
				h := float64(j) / 41
				a := float64(k)*math.Pi + t*8 + h*9
				w := 12 * (1 - .82*t) * math.Sin(math.Pi*h)
				g.at(w*math.Cos(a), -14+26*h+w*.38*math.Sin(a)).orb(.67, luminous(hue, alpha*(.7+.285*math.Sin(a))))
			}
		}
	case 9, 10:
		// A halo and seven moving stellar glints. The pulse crests at mid-cast.
		g.star(2.3+7.8*alpha, hue, t, math.Sqrt(alpha))
		for j := range 7 {
			a := float64(j)*math.Pi*2/7 + t*1.1
			d := (7 + float64(j%3)*2) * (1.1 - .47*math.Sin(t*math.Pi*1.5))
			shift := g.at(d*math.Cos(a), .73*d*math.Sin(a)-3*t)
			shift.star(1.3+.64*math.Sin(a*9+t*17), hue, t, alpha)
		}
	case 13:
		g.web(math.Min(1, t*1.5))
	case 1, 15:
		for i := range 7 {
			a := float64(i) * 2 * math.Pi / 7
			x, y := 0., 0.
			for k := 1; k < 6; k++ {
				u := a + .31*math.Sin(float64(k*3+i*5))
				r := float64(k) * 3.29 * math.Min(1, t*2)
				h, z := r*math.Cos(u), .56*r*math.Sin(u)
				g.beam(x, y, h, z, 1.2, luminous(color.NRGBA{30, 16, 12, 255}, alpha))
				g.beam(x, y+.38, h, z+.38, .23, luminous(hue, alpha))
				x, y = h, z
			}
		}
	case 3, 24:
		x, y := 0., 0.
		for j := 1; j <= 26; j++ {
			u, v := 3.5*math.Sin(float64(j*381)+float64(combat.Counter/3)), float64(-j)*4
			g.beam(x, y, u, v, 2.8, luminous(hue, .33*alpha))
			g.beam(x, y, u, v, .57, luminous(color.NRGBA{237, 246, 255, 255}, alpha))
			x, y = u, v
		}
		g.star(6, hue, t, alpha)
	case 22:
		// The circle lies on the floor, below the arriving company.
		for k := range 6 {
			a := float64(k)*math.Pi/3 + 1.12*t
			b := a + 2*math.Pi/3
			x, y := math.Cos(a)*14, math.Sin(a)*7
			g.beam(x, y, math.Cos(b)*14, math.Sin(b)*7, .38, luminous(hue, alpha))
			g.at(x, y).star(1.7, hue, t, alpha)
		}
		for k := range 80 {
			a, b := float64(k)*math.Pi/40, float64(k+1)*math.Pi/40
			g.beam(math.Cos(a)*15, math.Sin(a)*7.5, math.Cos(b)*15, math.Sin(b)*7.5, .48, luminous(hue, alpha))
		}
	default:
		return false
	}
	return true
}

// The source frame is a timing key only. Future factories without a style
// still get a visible impact in the HD renderer. The graphics audit rejects
// that path for every existing factory, including all travelling frames.
func (combat *CombatScreen) drawHDProjectile(dst *ebiten.Image, p *Projectile, frame *ebiten.Image) {
	if combat.groundEffect(p) || combat.drawVolley(dst, p, frame) {
		return
	}
	if p.aura != "" && p.Exploding {
		combat.drawSpellAura(dst, p)
		return
	}
	if !combat.drawImpact(dst, p, frame) {
		combat.drawUnknownEffect(dst, p)
	}
}

func (combat *CombatScreen) drawUnknownEffect(dst *ebiten.Image, p *Projectile) {
	g := combat.impactCenter(p, false)
	g.dst = dst
	g.star(5, color.NRGBA{255, 226, 168, 255}, float64(combat.Counter)*.04, 1)
}
