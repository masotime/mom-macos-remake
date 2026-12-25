package ai

import (
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"image"
)

func CureTarget(p *player.Player) *player.UnitStack {
	// DOS retains the first equal wound in the unit table. Splitting a
	// company can reorder the stack list without changing troop priority.
	var patient units.StackUnit
	for u := range p.Units() {
		damage := u.GetDamage()
		if damage <= 0 || u.IsUndead() || u.GetRealm() == data.DeathMagic {
			continue
		}
		if patient == nil || damage > patient.GetDamage() ||
			damage == patient.GetDamage() && u.RecruitmentOrder() < patient.RecruitmentOrder() {
			patient = u
		}
	}
	if patient == nil {
		return nil
	}
	return p.FindStackByUnit(patient)
}

// The computer's attack routine has a shorter range than some sources
// of sight. Use a visible view for scoring, then hit the whole square.
func armyInRange(p *player.Player, world player.AIServices, s *player.UnitStack) bool {
	m := world.GetMap(s.Plane())
	if m == nil {
		return false
	}
	pos := image.Pt(s.X(), s.Y())
	for _, c := range p.Cities {
		if c.Plane != s.Plane() {
			continue
		}
		radius := 2
		if c.HasWall() {
			radius = 3
		}
		if c.Buildings.Contains(building.BuildingOracle) {
			radius = 5
		}
		if m.WrapDistance(pos, image.Pt(c.X, c.Y)) <= radius {
			return true
		}
	}
	for _, ours := range p.Stacks {
		if !ours.IsEmpty() && ours.Plane() == s.Plane() && m.WrapDistance(pos, image.Pt(ours.X(), ours.Y())) <= 2 {
			return true
		}
	}
	return false
}

func EnemyArmy(p *player.Player, world player.AIServices, stasis bool) *player.UnitStack {
	others := world.GetEnemies(p)
	foes := hostileWizards(p, others)
	for _, other := range others {
		if other.IsNeutral() {
			foes = append(foes, other)
		}
	}
	// The spell hits a square. Rate its visible field troops together,
	// excluding garrisons, even when they have separate movement orders.
	var owner *player.Player
	var target units.StackUnit
	best := 0
	for _, other := range foes {
		var visible []units.StackUnit
		for _, s := range other.Stacks {
			if seen := p.ObserveEnemy(s); seen != nil && armyInRange(p, world, s) {
				visible = append(visible, seen.Units()...)
			}
		}
		for _, a := range groupArmies(visible) {
			if town, _ := world.FindCity(a.at.X, a.at.Y, a.at.Plane); town != nil {
				continue
			}
			score, eligible := 0, !stasis
			for _, u := range a.troops {
				score += militaryValue(u)
				eligible = eligible || u.GetBusy() != units.BusyStatusStasis
			}
			if eligible && score > best {
				best, owner, target = score, other, a.troops[0]
			}
		}
	}
	if target == nil {
		return nil
	}
	return owner.FindStackByUnit(target)
}
