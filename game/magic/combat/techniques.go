package combat

import (
	"image"
	"image/color"
	"math"
	"slices"
	"strings"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

const Technique EffectScope = "Ability"

type maneuver struct {
	name    string
	ability data.AbilityType
	frames  int
}

var maneuvers = []maneuver{
	{"Fire Breath", data.AbilityFireBreath, 33},
	{"Lightning Breath", data.AbilityLightningBreath, 30},
	{"Thrown", data.AbilityThrown, 29},
	{"Stoning Gaze", data.AbilityStoningGaze, 31},
	{"Death Gaze", data.AbilityDeathGaze, 31},
	{"Doom Gaze", data.AbilityDoomGaze, 31},
	{"Poison Touch", data.AbilityPoisonTouch, 27},
	{"Life Steal", data.AbilityLifeSteal, 35},
	{"Stoning Touch", data.AbilityStoningTouch, 31},
	{"Dispel Evil Touch", data.AbilityDispelEvil, 28},
	{"Death Touch", data.AbilityDeathTouch, 30},
	{"Destruction", data.AbilityNone, 28},
	{"Immolation", data.AbilityImmolation, 31},
	{"Cause Fear", data.AbilityCauseFear, 34},
	{"Melee", data.AbilityNone, 14},
	{"Wall of Fire", data.AbilityNone, 26},
	{"Vortex arc", data.AbilityNone, 24},
	{"Vortex eye", data.AbilityNone, 26},
}

func (m maneuver) effect() Effect { return Effect{Name: m.name, Scope: Technique, Frames: m.frames} }

func Abilities() []Effect {
	list := make([]Effect, 0, len(maneuvers))
	for _, x := range maneuvers {
		list = append(list, x.effect())
	}
	return list
}

// Choose a company that actually uses this ability when possible.
// An artifact power can be previewed on the player's chosen company.
func (e Effect) Performer(current units.Unit) units.Unit {
	if e.Scope != Technique {
		return current
	}
	for _, x := range maneuvers {
		if x.name != e.Name || x.ability == data.AbilityNone || current.HasAbility(x.ability) {
			continue
		}
		for _, u := range units.AllUnits {
			if u.HasAbility(x.ability) {
				return u
			}
		}
	}
	return current
}

func (q *effectTrack) contact(name string, a, d *ArmyUnit) {
	if q == nil || !q.visible(d) || !q.visible(a) {
		return
	}
	q.launch(name, image.Pt(a.X, a.Y), image.Pt(d.X, d.Y))
}

func (q *effectTrack) launch(name string, from, to image.Point) {
	i := slices.IndexFunc(maneuvers, func(m maneuver) bool { return m.name == name })
	if i < 0 {
		panic("unknown battle skill " + name)
	}
	e := maneuvers[i].effect()
	// Stagger multiple touches on the same figure. Haste can also
	// give a second opening attack. Keep ordinary contact immediate.
	delay := 0
	for _, other := range q.active {
		if other.at == to && other.clip.Scope == Technique {
			if other.clip.Name == "Melee" && name == "Melee" {
				return
			}
			if name != "Melee" {
				delay = max(delay, 8-other.tick-1)
			}
		}
	}
	q.active = append(q.active, cue{spellClock: spellClock{e, -1 - delay}, at: to, from: from, damage: -1})
}

// The observer is read-only. A contact shows the attempt. Damage
// indicators, casualties and healing are still owned by the exchange.
func (q *effectTrack) ThrowAttack(a, d *ArmyUnit, _ int)       { q.contact("Thrown", a, d) }
func (q *effectTrack) PoisonTouchAttack(a, d *ArmyUnit, _ int) { q.contact("Poison Touch", a, d) }
func (q *effectTrack) LifeStealTouchAttack(a, d *ArmyUnit, n int) {
	if n > 0 {
		q.contact("Life Steal", a, d)
	}
}
func (q *effectTrack) StoningTouchAttack(a, d *ArmyUnit, _ int) { q.contact("Stoning Touch", a, d) }
func (q *effectTrack) DispelEvilTouchAttack(a, d *ArmyUnit, _ int) {
	q.contact("Dispel Evil Touch", a, d)
}
func (q *effectTrack) DeathTouchAttack(a, d *ArmyUnit, _ int)  { q.contact("Death Touch", a, d) }
func (q *effectTrack) DestructionAttack(a, d *ArmyUnit, _ int) { q.contact("Destruction", a, d) }
func (q *effectTrack) StoneGazeAttack(a, d *ArmyUnit, _ int)   { q.contact("Stoning Gaze", a, d) }
func (q *effectTrack) DeathGazeAttack(a, d *ArmyUnit, _ int)   { q.contact("Death Gaze", a, d) }
func (q *effectTrack) DoomGazeAttack(a, d *ArmyUnit, _ int)    { q.contact("Doom Gaze", a, d) }
func (q *effectTrack) FireBreathAttack(a, d *ArmyUnit, _ int)  { q.contact("Fire Breath", a, d) }
func (q *effectTrack) LightningBreathAttack(a, d *ArmyUnit, _ int) {
	q.contact("Lightning Breath", a, d)
}
func (q *effectTrack) ImmolationAttack(a, d *ArmyUnit, _ int) { q.contact("Immolation", a, d) }
func (q *effectTrack) CauseFear(a, d *ArmyUnit, n int) {
	if n > 0 {
		q.contact("Cause Fear", a, d)
	}
}
func (q *effectTrack) MeleeAttack(a, d *ArmyUnit, _ []int) { q.contact("Melee", a, d) }
func (q *effectTrack) UnitKilled(*ArmyUnit)                {} // the casualty pass already owns the death pose
func (q *effectTrack) WallOfFire(d *ArmyUnit, _ int)       { q.contact("Wall of Fire", d, d) }

func (c spellClock) interaction(from, to radiance) bool {
	if c.tick < 0 || c.tick >= c.clip.Frames {
		return true
	}
	t := (float64(c.tick) + .5) / float64(c.clip.Frames)
	a := math.Sin(math.Pi * t)
	dx, dy := (to.x-from.x)/to.scale, (to.y-from.y)/to.scale
	target := to.at(0, -6)
	source := from.at(0, -8)
	dy += 2
	switch c.clip.Name {
	case "Fire Breath":
		// Project the snout along the line of attack. Scale down at
		// close quarters so the jet never originates past the victim.
		length := math.Hypot(dx, dy)
		d := min(.45, 6.6/max(1, length))
		muzzle := source.at(d*dx, d*dy+.47)
		vx, vy := (1-d)*dx, (1-d)*dy-.47
		muzzle.at(.5*vx, .5*vy).pass(plumePass, ember, t, 1.18*math.Hypot(vx, vy), 17.5, 0, math.Atan2(vy, vx))
		if t > .25 {
			f := (t - .25) / .75
			target.sparks(f, sun, 19, 9, 15)
			target.light(glowPass, ember, math.Sin(math.Pi*f)*.81, 24, 22, 0)
		}
	case "Lightning Breath", "Vortex arc":
		if c.clip.Name == "Vortex arc" {
			source = source.at(0, -7)
			dy += 7
		}
		for i := range 2 {
			source.arc(dx, dy, math.Floor(t*6)+float64(i)*18, stormBlue, a, true)
		}
		target.star(4.5, ice, t, a)
	case "Vortex eye":
		to.light(wavePass, ice, t, 31, 19, .52)
		target.light(spiralPass, stormBlue, t, 21, 23, 1)
	case "Thrown":
		u := min(1, t*1.55)
		p := source.at(dx*u, dy*u-7*math.Sin(math.Pi*u))
		p.chip(2, .53, u*12, t, color.NRGBA{224, 172, 94, 255})
		if u >= 1 {
			target.sparks(t, sun, 11, 7, 6)
		}
	case "Stoning Gaze", "Death Gaze", "Doom Gaze":
		hue := map[string]color.NRGBA{"Stoning Gaze": venom, "Death Gaze": violet, "Doom Gaze": crimson}[c.clip.Name]
		for _, x := range []float64{-1.32, 1.32} {
			p := source.at(x, -2.6)
			p.glint(1.58, hue, a)
			u := min(1, t*3)
			p.streak((dx-x)*u, (dy+2.6)*u, .92, hue, a)
		}
		if t > .29 {
			f := (t - .29) / .71
			switch c.clip.Name {
			case "Stoning Gaze":
				target.light(basaltPass, hue, f, 24, 22, 3)
			case "Death Gaze":
				target.light(mistPass, hue, f, 28, 29, 7)
			case "Doom Gaze":
				target.light(wrackPass, hue, f, 25, 29, 5)
			}
		}
	case "Poison Touch":
		target.light(mistPass, venom, t, 24, 18, 8)
		to.sparks(t, venom, 16, 9, 13)
	case "Life Steal":
		for i := range 9 {
			u := math.Mod(t+float64(i)*.113, 1)
			target.at(-dx*u, -dy*u+2.6*math.Sin(11*u)).diamond(1.33, violet, a)
		}
		source.light(glowPass, crimson, .69*a, 20, 20, 0)
	case "Stoning Touch":
		target.light(basaltPass, venom, t, 24, 23, 0)
	case "Dispel Evil Touch":
		target.diamond(5.7*a, pearl, a)
		target.light(wavePass, sun, t, 24, 24, .2)
	case "Death Touch":
		target.light(mistPass, violet, t, 24, 28, 7)
		target.talons(t, violet)
	case "Destruction":
		target.light(wrackPass, crimson, t, 25, 27, 0)
		target.sparks(t, ember, 22, 11, 12)
	case "Wall of Fire", "Immolation":
		to.at(0, -4).flare(33, ember, t, 26, 34)
		if c.clip.Name == "Immolation" {
			source.light(glowPass, ember, a*.61, 22, 21, 0)
		}
	case "Cause Fear":
		target.light(mistPass, violet, t, 30, 30, 2)
		target.light(maskPass, crimson, t, 18, 18, 1)
	case "Melee":
		p := target.at(-dx*.28, -dy*.28)
		p.star(3.8, sun, t, a)
		p.sparks(t, sun, 7, 5, 5)
	default:
		return false
	}
	return true
}

func (e Effect) vortex() bool { return e.Scope == Technique && strings.HasPrefix(e.Name, "Vortex ") }
