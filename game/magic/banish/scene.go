package banish

import (
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/banish/hdart"
	"github.com/kazzmir/master-of-magic/game/magic/cinema"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
)

//go:embed lightning.kage
var arcSource []byte

//go:embed ascent.kage
var ascentSource []byte

func shader(source []byte) func() *ebiten.Shader {
	return sync.OnceValue(func() *ebiten.Shader {
		sh, err := ebiten.NewShader(source)
		if err != nil {
			panic(err)
		}
		return sh
	})
}

var lightning = shader(arcSource)
var ascent = shader(ascentSource)

// Scene draws any instant directly. The studio can scrub in either
// direction without replaying audio, motion, or the particle simulation.
type Scene struct {
	encounter                   Encounter
	caster, defender, surrender *cinema.Actor
	axe, spear                  *hdart.Plate
}

func (s *Scene) Prepare(e Encounter) error {
	if e.Defender < data.WizardMerlin || e.Defender > data.WizardKali ||
		!e.Raiders && (e.Attacker < data.WizardMerlin || e.Attacker > data.WizardKali) {
		return fmt.Errorf("invalid wizards in banishment %+v", e)
	}
	if e.Attacker != s.encounter.Attacker || e.Raiders {
		s.caster.Close()
		s.caster = nil
	}
	if e.Defender != s.encounter.Defender || !e.Raiders {
		s.surrender.Close()
		s.surrender = nil
	}
	if e.Defender != s.encounter.Defender {
		s.defender.Close()
		s.defender = nil
	}
	s.encounter = e
	var err error
	if s.defender == nil {
		if s.defender, err = cinema.Open(cinema.Defend, e.Defender); err != nil {
			return err
		}
	}
	if s.axe == nil {
		if s.axe, err = hdart.Load("axe"); err != nil {
			return err
		}
	}
	if s.spear == nil {
		if s.spear, err = hdart.Load("spear"); err != nil {
			return err
		}
	}
	if s.caster == nil && !e.Raiders {
		if s.caster, err = cinema.Open(cinema.Cast, e.Attacker); err != nil {
			return err
		}
	}
	if s.surrender == nil && e.Raiders {
		if s.surrender, err = cinema.Open(cinema.Surrender, e.Defender); err != nil {
			return err
		}
	}
	// Prime the scenery and shaders before starting the cue.
	skin.Laboratory()
	lightning()
	ascent()
	return nil
}

func (s *Scene) Close() {
	s.surrender.Close()
	s.defender.Close()
	s.caster.Close()
	s.spear.Close()
	s.axe.Close()
	*s = Scene{}
}

func ease(t float64) float64 {
	u := min(1, max(0, t))
	return u * u * (3 - 2*u)
}

type moment struct {
	frame, entry, charge, bolt, impact, lift, light float64
	defense                                         cinema.Role
}

// DefenderDetail keeps both palms and the face in the studio close-up.
// Follow the crouch, recoil and ascent without moving the main camera.
func DefenderDetail(tick int, raiders bool) image.Rectangle {
	a := at(tick, raiders)
	bend := ease((a.frame - Approach) / (Charge + 30 - Approach))
	if !raiders {
		bend *= 1 - ease((a.frame-Strike)/27)
	}
	// Follow the glance up at the guards, then the bow.
	offset := 11*bend - 39*a.lift
	if a.defense == cinema.Surrender {
		u := a.frame - Strike
		offset += 9*ease((u-46)/130) - 4*ease(u/43)*(1-ease((u-52)/55))
	}
	top := 77 + int(math.Round(offset))
	return image.Rect(75, top, 160, top+44)
}

func at(tick int, raiders bool) moment {
	t := float64(max(0, min(tick, Duration-1)))
	a := moment{frame: t, entry: ease((t - Approach) / (Charge - Approach))}
	a.defense = cinema.Defend
	if raiders {
		if t > Strike {
			a.defense = cinema.Surrender
		}
		return a
	}
	a.charge = ease((t-Charge)/46) * (1 - ease((t-Ascend+6)/13))
	a.bolt = ease((t-Strike+5)/5) * (1 - ease((t-Ascend+4)/6))
	a.impact = ease((t-Strike+2)/9) * (1 - ease((t-Ascend+4)/14))
	a.lift = ease((t - Ascend) / (Aftermath - Ascend))
	a.light = min(1, (.51*a.charge+.56*a.impact)*(.91+.13*math.Cos(.51*t)+.079*math.Cos(.89*t)))
	return a
}

// The studio panel is 320 by 200. In a wider game viewport keep the
// silhouettes anchored to the lower edge and centre the action.
func (s *Scene) Draw(dst *ebiten.Image, tick int) {
	e := s.encounter
	a := at(tick, e.Raiders)
	w, h := scale.Unscale(dst.Bounds().Dx()), scale.Unscale(dst.Bounds().Dy())
	x, y := float64(w-320)*.5, float64(h-200)
	dst.Fill(color.Black)
	skin.CoverPixels(dst, skin.Laboratory(), dst.Bounds(), .61)
	cool := color.NRGBA{92, 130, 255, 255}
	skin.Glow(dst, x+154, y+175, 117, 24, cool, .46+a.light*.44)
	skin.Glow(dst, x+95, y+106, 141, 100, cool, .11+.71*a.impact)
	skin.Glow(dst, x+225, y+98, 108, 94, cool, .86*a.light)
	if a.lift < 1 && s.defender != nil {
		actor, pose := s.defender, int(a.frame)
		if a.defense == cinema.Surrender {
			if s.surrender != nil {
				actor = s.surrender
			} else {
				// A damaged installation may be missing the final take.
				// Keep the last braced pose and avoid a phantom impact.
				pose = Strike
			}
		}
		pic, _, _ := actor.At(pose)
		drawLoser(dst, x, y, pic, a)
	}
	if a.entry > 0 {
		step := int(math.Round(14 * a.entry))
		// A halberdier in the back rank, then the wizard and three
		// guards between the casting hand and the camera.
		arrive := 1 - a.entry
		// Put the axe behind the back shoulder. If placed beside the
		// cheek its bevel reads as a white wedge across the profile.
		station := x + 249 + .47*x
		if !e.Raiders {
			station += 11
		}
		plate(dst, s.axe, step, 15, station+104*arrive, y+77+64*arrive, 112, 134, a.light)
		if !e.Raiders && s.caster != nil {
			frame, px, py := s.caster.At(int(a.frame))
			left, top := 192+104*arrive, 44+89*arrive
			hx, hy := left+128*px, top+156*py
			if a.charge > 0 || a.impact > 0 {
				drawArc(dst, x, y, hx, hy, a)
			}
			// Each exposure already includes the light on the hair, hand
			// and sleeve. Keep the arc behind the fingers and bloom in front.
			op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
			op.GeoM.Scale(128/float64(frame.Bounds().Dx()), 156/float64(frame.Bounds().Dy()))
			op.GeoM.Translate(x+left, y+top)
			op.GeoM = scale.ScaleGeom(op.GeoM)
			dst.DrawImage(frame, &op)
			if a.charge > 0 {
				skin.Glow(dst, x+hx, y+hy, 11, 10, color.NRGBA{175, 221, 255, 255}, a.charge*.83)
			}
		}
		// Keep the left spear on the outside of the crouching figure.
		// The two front ranks arrive on different steps.
		for _, g := range []struct{ cx, top, size, delay float64 }{
			{154, 121, 1, 4}, {202, 129, .91, 10}, {302, 123, 1.045, 1},
		} {
			move := ease((a.frame - Approach - g.delay) / (Charge - Approach - g.delay))
			dx := x + g.cx - 48*g.size + .6*(g.cx-112)*(1-move)
			plate(dst, s.spear, int(math.Round(14*move)), 15, dx, y+g.top+85*(1-move), 96*g.size, 92*math.Abs(g.size), a.light)
		}
	}
	report := ease((a.frame - Aftermath - 6) / 10)
	title, body := e.report()
	skin.Mist(dst, x+160, 11, 213, 45, color.NRGBA{5, 6, 15, 255}, .87)
	header := image.Rect(7, 3, w-7, 21)
	if a.frame < Aftermath+6 {
		skin.Center(dst, e.headline(), header, 13, skin.Gold, float32(ease((Aftermath+6-a.frame)/8)))
	}
	if report > 0 {
		skin.Center(dst, title, header, 13, skin.Gold, float32(report))
		skin.Center(dst, body, image.Rect(9, 22, w-9, 35), 8.5, skin.Cream, float32(report))
	}
	blackout := 1 - ease(a.frame/15)*ease((Duration-1-a.frame)/17)
	if blackout > 0 {
		skin.Fill(dst, image.Rect(0, 0, w+1, h+1), color.NRGBA{0, 0, 0, 255}, float32(blackout))
	}
}

// The light catches each guard after he reaches his mark.
func plate(dst *ebiten.Image, r *hdart.Plate, n, lit int, x, y, w, h, strength float64) {
	if r == nil {
		return
	}
	frame := r.Frame(n)
	var op ebiten.DrawImageOptions
	op.Filter = ebiten.FilterLinear
	op.GeoM.Scale(w/float64(frame.Bounds().Dx()), h/float64(frame.Bounds().Dy()))
	op.GeoM.Translate(x, y)
	op.GeoM = scale.ScaleGeom(op.GeoM)
	if strength < 1 {
		dst.DrawImage(frame, &op)
	}
	if strength > 0 {
		op.ColorScale.ScaleAlpha(float32(strength))
		dst.DrawImage(r.Frame(lit), &op)
	}
}

func drawLoser(dst *ebiten.Image, x, y float64, pic *ebiten.Image, a moment) {
	// Anchor the hem and shoes at y=167. Only the ascent leaves a pool
	// of light behind. A separate ground ellipse made the feet float.
	if a.lift > 0 {
		skin.Glow(dst, x+115, y+168, 50, 9, color.NRGBA{81, 128, 255, 255}, .63*a.lift*(1-a.lift))
	}
	cinema.Contact(dst, pic, x+75, y+65, 80, 108, .61*(1-ease(a.lift*21)))
	w, h := pic.Bounds().Dx(), pic.Bounds().Dy()
	op := ebiten.DrawRectShaderOptions{}
	op.Images[0] = pic
	op.GeoM.Scale(80/float64(w), 108/float64(h))
	op.GeoM.Translate(x+75, y+65-39*a.lift)
	op.GeoM = scale.ScaleGeom(op.GeoM)
	op.Uniforms = map[string]any{"Flash": float32(a.light), "Rise": float32(a.lift)}
	dst.DrawRectShader(w, h, ascent(), &op)
	// Embers lag behind the rising figure, rather than moving with it.
	if a.lift > 0 {
		for j := range 146 {
			n := float64(j)
			u := (a.frame-Ascend)/47 - math.Mod(.731*n, 1)*.52
			if u < 0 || u > 1 {
				continue
			}
			dx := (22 + 7*u) * math.Sin(n*4.521+u*.81)
			dy := 166 - 69*math.Mod(n*.4321, 1) - 61*u
			skin.Glow(dst, x+115+dx, y+dy, .24+math.Mod(n*.581, .64), 1.4+u, color.NRGBA{163, 213, 255, 255}, math.Sin(math.Pi*u))
		}
	}
}

func drawArc(dst *ebiten.Image, x, y, hx, hy float64, a moment) {
	op := ebiten.DrawRectShaderOptions{}
	op.GeoM.Translate(x+48, y+34)
	op.GeoM = scale.ScaleGeom(op.GeoM)
	op.Uniforms = map[string]any{
		"Hand": [2]float32{float32(hx), float32(hy)},
		"Tick": float32(a.frame), "Charge": float32(a.charge), "Bolt": float32(a.bolt),
		"Strike": float32(a.impact), "Shell": float32(ease((a.frame - Strike - 8) / 11)),
	}
	dst.DrawRectShader(224, 148, lightning(), &op)
}
