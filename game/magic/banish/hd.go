package banish

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/audio"
	playerlib "github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

// Outcome must be determined before the loser's surviving towns change hands.
type Outcome int

const (
	Exiled Outcome = iota
	FinalCity
	RealmDissolved
)

type exileScene struct {
	outcome            Outcome
	attacker, defender *playerlib.Player
	tick               uint64
}

func (s exileScene) report() (string, string) {
	name := s.defender.Wizard.Name
	switch s.outcome {
	case FinalCity:
		if s.defender.IsHuman() {
			return "Defeat", "Your last city has fallen."
		}
		return name + " has fallen", "The last city of this realm has fallen."
	case RealmDissolved:
		return name + " cannot return", "The remaining settlements are now independent."
	}
	if s.defender.IsHuman() {
		return "Banished", "Cast the Spell of Return to establish a new fortress."
	}
	return name + " is banished", "A new fortress may yet rise through the Spell of Return."
}

func ease(t float64) float64 {
	t = min(1, max(0, t))
	return t * t * (3 - 2*t)
}

func (s *exileScene) draw(dst *ebiten.Image) {
	t := float64(s.tick)
	skin.CoverPixels(dst, skin.Exile(), dst.Bounds(), 1)
	w, h := scale.Unscale(dst.Bounds().Dx()), scale.Unscale(dst.Bounds().Dy())
	x, y := w*23/100, h*41/100
	l, r := image.Pt(x, y), image.Pt(w-x, y)
	rise := ease((t - 18) / 46)
	discharge := ease((t - 46) / 36)
	gone := ease((t - 81) / 68)
	opacity := float32(1 - gone)
	radius := min(32, w/11)
	gold := skin.Gold
	cold := color.NRGBA{128, 220, 255, 255}
	skin.Motes(dst, image.Pt(scale.Scale(w/2), scale.Scale(h/2)), scale.Scale(47), scale.Scale(75), 1.4*t, cold, .76)
	// A wave of sparks jumps from the victor's seal to the besieged city.
	if rise > 0 && gone < 1 {
		for j := range 3 {
			last := float64(l.Y)
			for i := range 84 {
				f := float64(i) / 84
				at := func(n int) float32 { return scale.Scale(float32(l.X) + float32(r.X-l.X)*float32(n)/84) }
				a := math.Pi * f
				ny := float64(l.Y) + math.Sin(a)*(3.9*math.Sin(float64(i)*.391+t*.146+float64(j))+
					1.11*math.Cos(float64(i)*2.86+t*.21)+float64(j-1)*7.4)
				c := cold
				if j == 1 {
					c = gold
				}
				c.A = uint8(231 * rise * ease((discharge-f)*14) * (1 - gone))
				if c.A > 0 {
					vector.StrokeLine(dst, at(i), scale.Scale(float32(last)), at(i+1), scale.Scale(float32(ny)), scale.Scale(float32(.42)), c, true)
				}
				last = ny
			}
		}
	}
	var lhs *ebiten.Image
	victor := s.attacker.Wizard.Name
	if s.attacker.IsNeutral() {
		lhs = skin.RaiderCaptain()
		victor = "Raiders"
	} else {
		lhs = skin.Wizard(int(s.attacker.Wizard.Base))
	}
	skin.Orb(dst, lhs, l, radius, s.tick, 1)
	if gone < 1 {
		r.Y -= int(29 * gone)
		skin.Orb(dst, skin.Wizard(int(s.defender.Wizard.Base)), r, max(1, int(float64(radius)*(1-gone))), s.tick, opacity)
	}
	if discharge > 0 {
		for j := range 126 {
			n := float64(j)
			f := math.Mod(n*.618033989+(t-63)*.009, 1)
			if f < 0 {
				continue
			}
			angle := n*2.39 + t*.056
			px, py := float64(w-x)*(1-f)+float64(w/2)*f+34*math.Cos(angle)*(1-f),
				float64(y)*(1-f)+float64(h)*.073*f+29*math.Sin(angle)*(1-f)-11*math.Sin(f*math.Pi)
			c := cold
			if j%4 == 0 {
				c = gold
			}
			c.A = uint8(255 * discharge * (1 - ease((t-142)/51)) * math.Sin(f*math.Pi))
			vector.FillCircle(dst, scale.Scale(float32(px)), scale.Scale(float32(py)), scale.Scale(float32(.15+.53*f)), c, true)
		}
	}
	for i, title := range []string{victor, s.defender.Wizard.Name} {
		cx := []int{x, w - x}[i]
		bb := image.Rect(cx-47, y+radius+6, cx+47, y+radius+21)
		skin.Fill(dst, bb, skin.Field, .9)
		skin.Center(dst, title, bb.Inset(1), 9, skin.Cream, 1)
	}
	title, body := s.report()
	if t < 82 {
		title = "The fortress falls"
		if s.outcome == FinalCity {
			title = "The last city falls"
		}
		body = fmt.Sprintf("%s broke through the defenses of %s.", victor, s.defender.Wizard.Name)
	}
	skin.Center(dst, title, image.Rect(12, h-52, w-12, h-27), 16, skin.Gold, 1)
	skin.Center(dst, body, image.Rect(24, h-28, w-24, h-9), 9.5, skin.Cream, 1)
}

func showExile(cache *lbx.LbxCache, attacker, defender *playerlib.Player, outcome Outcome) (func(coroutine.YieldFunc) error, func(*ebiten.Image)) {
	scene := &exileScene{attacker: attacker, defender: defender, outcome: outcome}
	yell, err := audio.LoadSound(cache, 35)
	return func(yield coroutine.YieldFunc) error {
		for scene.tick = 0; scene.tick < 239; scene.tick++ {
			if scene.tick == 82 && err == nil && yell != nil {
				yell.Play()
			}
			if err := yield(); err != nil {
				return err
			}
		}
		return nil
	}, scene.draw
}
