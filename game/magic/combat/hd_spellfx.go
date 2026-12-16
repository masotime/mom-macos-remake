package combat

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

// Classic animation frames remain available in the classic renderer.
// The HD spell clock and art are independent of the frame pointers.
func (combat *CombatScreen) impactFrames(index int) ([]*ebiten.Image, error) {
	return combat.ImageCache.GetImages("cmbtfx.lbx", index)
}

func (combat *CombatScreen) curseFrames(index int) ([]*ebiten.Image, error) {
	return combat.ImageCache.GetImages("resource.lbx", index)
}

func hdCast(name string, target *ArmyUnit, effect ProjectileEffect) *Projectile {
	return (&Projectile{Target: target, Effect: effect}).present(name)
}

func (s *CombatScreen) missile(name string, index, split int, target *ArmyUnit, effect ProjectileEffect) *Projectile {
	if scale.HD {
		return hdCast(name, target, effect)
	}
	images, _ := s.impactFrames(index)
	if name == "Doom Bolt" {
		return s.createVerticalSkyProjectile(target, images[:split], images[split:], effect)
	}
	return s.createSkyProjectile(target, images[:split], images[split:], effect)
}

func (s *CombatScreen) impact(name string, index int, target *ArmyUnit, position UnitPosition, effect ProjectileEffect) *Projectile {
	if scale.HD {
		return hdCast(name, target, effect)
	}
	read := s.impactFrames
	if name == "Warp Creature" || name == "Shatter" {
		read = s.curseFrames
	}
	frames, _ := read(index)
	return s.createUnitProjectile(target, frames, position, effect)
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
	g.light(glintPass, hue, min(1, alpha), r*3.8, r*3.8, 1.2+.21*math.Sin(t*6))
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

// Ground features pass behind the companies. Clouds, missiles and
// spells on the body pass in front. Panning or zooming during the cast
// must move both passes together, including an empty or destroyed tile.
func (combat *CombatScreen) atTile(dst *ebiten.Image, x, y int) radiance {
	m := combat.GetCameraMatrix()
	px, py := m.Apply(float64(x), float64(y))
	return radiance{dst, px * scale.ScaleAmount, py * scale.ScaleAmount, scale.ScaleAmount * combat.CameraScale}
}

func (combat *CombatScreen) groundEffect(p *Projectile) bool {
	return p.fx.clip.underfoot()
}

func (combat *CombatScreen) drawImpact(dst *ebiten.Image, p *Projectile) bool {
	u := p.Target
	if u == nil {
		return false
	}
	// An army-wide cast cannot give away a concealed company's position.
	// Ground spells use a coordinate-only anchor.
	if u.Unit != nil && !combat.IsUnitVisible(u) {
		return true
	}
	return p.fx.draw(combat.atTile(dst, u.X, u.Y))
}

func (combat *CombatScreen) drawHDProjectile(dst *ebiten.Image, p *Projectile, frame *ebiten.Image) {
	if combat.groundEffect(p) || combat.drawVolley(dst, p, frame) {
		return
	}
	if !combat.drawImpact(dst, p) {
		combat.drawUnknownEffect(dst, p)
	}
}

func (combat *CombatScreen) drawUnknownEffect(dst *ebiten.Image, p *Projectile) {
	g := radiance{dst, p.X * scale.ScaleAmount, p.Y * scale.ScaleAmount, scale.ScaleAmount * combat.CameraScale}
	g.star(5, color.NRGBA{255, 226, 168, 255}, float64(combat.Counter)*.04, 1)
}
