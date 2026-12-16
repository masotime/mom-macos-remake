package combat

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// Make detached copies of the two dressed companies. No event queue,
// hidden RNG, previous damage or stored state participates in a seek.
func previewUnit(template *ArmyUnit) *ArmyUnit {
	u := *template
	body := *template.Unit.(*units.OverworldUnit)
	u.Unit = &body
	return &u
}

func (r *Rehearsal) DrawPreview(dst *ebiten.Image, v RehearsalView, p Preview, tick int) bool {
	if p.Name == "" || p.Variant < 0 || p.Variant >= len(p.Variants()) {
		return false
	}
	tick = min(max(0, tick), p.Duration()-1)
	c := &r.screen
	v.Motion = Rest
	r.position(v, tick)
	z := min(5., max(1., v.Zoom))
	switch {
	case p.ArmyWide():
		if v.Framing == Pair || p.Name == "Call Lightning" {
			z = min(z, 2.13)
		} else {
			z = min(z, 2.63)
		}
	case p.Scope == TerrainEffect:
		z = min(z, 3.2)
	case p.Scope == Technique:
		z = min(z, 3.8)
	case v.Framing == Pair:
		z = min(z, 3.25)
	default:
		z = min(z, 4.2)
	}
	c.CameraScale = z
	c.Model.AttackingArmy.Enchantments = nil
	if p.Name == "Mass Invisibility" && tick >= p.Start()+p.Frames {
		c.Model.AttackingArmy.Enchantments = []data.CombatEnchantment{data.CombatEnchantmentMassInvisibility}
	}
	defer func() { c.Model.AttackingArmy.Enchantments = nil }()
	x, y := 160., 100+9*z
	var camera ebiten.GeoM
	camera.Translate(-14, -14)
	camera.Rotate(-math.Pi / 4)
	camera.Scale(20*z, 11*z)
	camera.Translate(x, y)
	r.board(dst, v, camera)
	center := radiance{dst, x * scale.ScaleAmount, y * scale.ScaleAmount, scale.ScaleAmount * z}
	if p.Scope == Technique {
		return r.exchange(v, p, center, tick)
	}
	if p.Scope == TerrainEffect {
		return r.terrain(v, p, center, tick)
	}
	if p.ArmyWide() {
		return r.companies(v, p, center, tick)
	}
	if v.Framing == Pair {
		if !r.drawCompany(dst, v, r.actor, x-23*z, y, 1) {
			return false
		}
		center = center.at(23, 0)
	}
	return r.subject(v, p, previewUnit(r.actor), center, tick)
}

func (r *Rehearsal) company(v RehearsalView, u *ArmyUnit, g radiance, alpha float64) bool {
	return r.drawCompany(g.dst, v, u, g.x/scale.ScaleAmount, g.y/scale.ScaleAmount, alpha)
}

func (r *Rehearsal) subject(v RehearsalView, p Preview, u *ArmyUnit, g radiance, tick int) bool {
	t := tick - p.Start()
	c := spellClock{p.Effect, t}
	if p.Scope == Persistent {
		if t >= 0 {
			addStatus(u, p.Status)
			if p.Also != p.Status {
				addStatus(u, p.Also)
			}
		}
		return r.company(v, u, g, 1)
	}
	before := t < p.Frames
	result := p.result()
	if p.underfoot() && !c.draw(g) {
		return false
	}
	p.status(u, t)
	alpha := 1.
	switch {
	case p.Scope == Conjure:
		u.Height = risingHeight(t)
		if p.Name == "Animate Dead" && t >= 0 {
			g.at(0, -4).light(mistPass, violet, (float64(t)+.5)/60, 35, 29, 3)
		}
	case result == "Control changes" && !before:
		u.Unit.(*units.OverworldUnit).Banner = r.target.Unit.GetBanner()
	case result == "Hidden from enemy" && !before:
		alpha = 0
	case result == "Recalled":
		alpha = min(1, max(0, float64(p.Frames-t)/15))
	case result == "Defeated" && !before:
		alpha = max(0, 1-float64(t-p.Frames)/LostUnitsMax)
	case result == "Restore a figure":
		if before || p.Name == "Regeneration" && tick < p.nextRound()+18 {
			loseFigure(u, LostUnitsMax)
		}
	case result == "Hit" && !before:
		loseFigure(u, t-p.Frames)
		u.Defending = true
		r.screen.meleeStart = uint64(p.Start() + p.Frames)
	case p.Name == "Dispel Magic" || p.Name == "Dispel Magic True":
		if result == "Dispel vortex" {
			if before {
				g.at(0, 4).weather(skin.Cyclone, 30, 34, uint64(tick), 1)
			}
			return c.draw(g)
		}
		if before || result == "Spell holds" {
			if result == "Remove boon" {
				u.Enchantments = []data.UnitEnchantment{data.UnitEnchantmentHolyArmor}
			} else {
				u.Curses = []data.UnitEnchantment{data.UnitCurseWeakness}
			}
		}
	}
	if !r.company(v, u, g, alpha) {
		return false
	}
	if p.Name == "Regeneration" && result == "Restore a figure" {
		repeat := p.Effect
		repeat.Frames = 36
		if !(spellClock{repeat, tick - p.nextRound()}).draw(g) {
			return false
		}
	}
	return p.underfoot() || c.draw(g)
}

func loseFigure(u *ArmyUnit, age int) {
	if n := u.VisibleFigures(); n >= 2 {
		body := u.Unit.(*units.OverworldUnit)
		body.Damage = body.GetMaxHealth() * (body.GetVisibleCount() - n + 1) / body.GetVisibleCount()
		if age >= 0 && age < LostUnitsMax {
			u.LostUnits = 1
			u.LostUnitsTime = LostUnitsMax - age
		}
	}
}

// Three companies per side make area of effect and ownership legible.
// In the close view the unaffected side drops out of the composition.
func (r *Rehearsal) companies(v RehearsalView, p Preview, g radiance, tick int) bool {
	t := tick - p.Start()
	both := v.Framing == Pair || p.Name == "Call Lightning"
	if both {
		if !r.row(v, p, g.at(0, -16), t, false) {
			return false
		}
		return r.row(v, p, g.at(0, 15), t, true)
	}
	return r.row(v, p, g, t, p.touches(true) && !p.touches(false))
}

func (r *Rehearsal) row(v RehearsalView, p Preview, g radiance, t int, friend bool) bool {
	base := r.actor
	if !friend {
		base = r.target
	}
	for i := range 3 {
		u := previewUnit(base)
		x := float64(i - 1)
		pos := g.at(34*x, 3.9*math.Abs(x))
		selected := p.touches(friend)
		age := t - p.Frames
		alpha := 1.
		if selected {
			switch p.Name {
			case "Disenchant Area", "Disenchant True":
				if age < 0 || p.Variant != 0 {
					if friend {
						u.Curses = []data.UnitEnchantment{data.UnitCurseVertigo}
					} else {
						u.Enchantments = []data.UnitEnchantment{data.UnitEnchantmentFlameBlade}
					}
				}
			case "Mass Healing":
				if p.Variant == 0 && age < 0 {
					loseFigure(u, LostUnitsMax)
				}
			case "Call Chaos":
				e := p.chaos(i)
				if e.Status != data.UnitEnchantmentNone {
					(Preview{Effect: e}).status(u, age)
				}
				outcome := age - e.Frames
				switch e.Name {
				case "Healing":
					if outcome < 0 {
						loseFigure(u, LostUnitsMax)
					}
				case "Disintegrate":
					if outcome >= 0 {
						alpha = max(0, 1-float64(outcome)/LostUnitsMax)
					}
				case "Doom Bolt", "Fire Bolt", "Warp Lightning":
					if outcome >= 0 {
						loseFigure(u, outcome)
					}
				}
			case "Wrack":
				if p.trigger(i) && age >= 50 {
					loseFigure(u, age-50)
				}
			default:
				if p.result() == "Hit" && age >= 0 {
					loseFigure(u, age)
				}
			}
		}
		if selected && age >= 0 {
			switch p.result() {
			case "Hidden from enemy":
				alpha = 0
			case "Defeated":
				alpha = max(0, 1-float64(age)/LostUnitsMax)
			}
		}
		if !r.company(v, u, pos, alpha) {
			return false
		}
		if selected && !(spellClock{p.Effect, t}).draw(pos) {
			return false
		}
		if !friend && p.Name == "Call Chaos" {
			if e := p.chaos(i); e.Name != "" && !(spellClock{e, age}).draw(pos) {
				return false
			}
		}
		if !friend && p.repeat() {
			round := t + p.Start() - p.nextRound()
			if p.Name == "Call Lightning" {
				for j := range p.bolts() {
					at := (j + 1) % 3
					if p.Variant == 3 {
						at = 1
					}
					if i == at && !(spellClock{LookupEffect("Lightning Bolt"), round - j*lightningInterval}).draw(pos) {
						return false
					}
				}
			} else if p.trigger(i) {
				e := p.Effect
				e.Frames = 36
				if !(spellClock{e, round}).draw(pos) {
					return false
				}
			}
		}
	}
	return true
}

func (p Preview) trigger(index int) bool { return p.Variant == 0 || p.Variant == 1 && index == 1 }

func (r *Rehearsal) exchange(v RehearsalView, p Preview, g radiance, tick int) bool {
	t := tick - p.Start()
	a, b := previewUnit(r.actor), previewUnit(r.target)
	theta := (float64(a.Facing) - 2) * math.Pi / 4
	k := 18.
	if p.Name == "Melee" {
		k = 11
	}
	dx, dy := k*math.Cos(theta), k*math.Sin(theta)*.55
	left, right := g.at(-dx, -dy), g.at(dx, dy)
	a.Attacking = tick >= 9
	b.Defending = t >= 0
	if p.Name == "Wall of Fire" {
		right = g
		z := r.screen.CameraScale
		var camera ebiten.GeoM
		camera.Scale(z, z)
		camera.Translate(g.x/scale.ScaleAmount, g.y/scale.ScaleAmount-6*z)
		for i := -2; i < 2; i++ {
			x := float64(i)
			edge := parapet{ax: x * 14, ay: math.Abs(x) * 7.8, bx: (x + 1) * 14, by: math.Abs(x+1) * 7.8, fire: true, stone: true, phase: x + 2}
			r.screen.drawParapet(g.dst, TilePoint{Tile: &Tile{}}, edge, camera)
		}
		if !r.company(v, b, right, 1) {
			return false
		}
	} else if p.vortex() {
		if p.Name == "Vortex eye" {
			left, right = g, g
		}
		if !r.company(v, b, right, 1) {
			return false
		}
		left.at(0, 4).weather(skin.Cyclone, 30, 34, uint64(tick), 1)
	} else if v.Framing == Company {
		left, right = g.at(-dx*2, -dy*2), g
		if !r.company(v, b, right, 1) {
			return false
		}
	} else {
		if dy < 0 && !r.company(v, b, right, 1) {
			return false
		}
		if !r.company(v, a, left, 1) {
			return false
		}
		if dy >= 0 && !r.company(v, b, right, 1) {
			return false
		}
	}
	return (spellClock{p.Effect, t}).interaction(left, right)
}

func (r *Rehearsal) terrain(v RehearsalView, p Preview, g radiance, tick int) bool {
	t := tick - p.Start()
	switch p.Name {
	case "Earth to Mud":
		if t > 24 {
			for i := -1; i <= 1; i++ {
				for j := -1; j <= 1; j++ {
					g.at(float64(i+j)*14, 8+float64(j-i)*7.8).weather(skin.Quagmire, 32, 16, uint64(tick), min(1, float32(t-24)/21))
				}
			}
		}
		return (spellClock{p.Effect, t}).draw(g) && r.company(v, r.actor, g, 1)
	case "Magic Vortex":
		if t >= 0 {
			off := 0.
			if p.Variant == 0 {
				off = 17 * math.Sin(float64(t)/32)
			}
			g.at(off, 4).weather(skin.Cyclone, 30, 34, uint64(tick), min(1, float32(t+1)/16))
		}
	case "Disrupt", "Wall of Fire", "Wall of Darkness":
		z := r.screen.CameraScale
		var camera ebiten.GeoM
		camera.Scale(z, z)
		camera.Translate(g.x/scale.ScaleAmount, g.y/scale.ScaleAmount)
		tile := Tile{FireActive: uint64(p.Start()), DarknessActive: uint64(p.Start())}
		for j := -2; j <= 1; j++ {
			x := float64(j)
			destroyed := p.Name == "Disrupt" && p.Variant == 0 && t >= p.Frames && j == -1
			edge := parapet{ax: x * 14, ay: math.Abs(x) * 7.8, bx: (x + 1) * 14, by: math.Abs(x+1) * 7.8,
				stone: true, rubble: destroyed, phase: x + 2, fire: t >= 0 && p.Name == "Wall of Fire", dark: t >= 0 && p.Name == "Wall of Darkness"}
			r.screen.drawParapet(g.dst, TilePoint{Tile: &tile}, edge, camera)
		}
		if p.Name == "Disrupt" {
			g = g.at(-7, 3.9)
		}
	default:
		return false
	}
	return (spellClock{p.Effect, t}).draw(g)
}
